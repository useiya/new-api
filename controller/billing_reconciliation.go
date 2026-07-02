package controller

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
)

const batchUpdateEnabledOptionKey = "BatchUpdateEnabled"

type billingReconciliationRepairRequest struct {
	Issue  service.BillingReconciliationIssue `json:"issue"`
	DryRun bool                               `json:"dry_run"`
}

func GetBillingSafetyStatus(c *gin.Context) {
	common.ApiSuccess(c, buildBillingSafetyStatus())
}

func DisableBatchUpdate(c *gin.Context) {
	pendingBefore := model.PendingBatchUpdateRecords()
	if err := model.UpdateOption(batchUpdateEnabledOptionKey, "false"); err != nil {
		common.ApiError(c, err)
		return
	}
	model.FlushBatchUpdates()
	pendingAfter := model.PendingBatchUpdateRecords()

	model.RecordOperationAuditLog(
		c.GetInt("id"),
		"disabled batch quota updates",
		c.ClientIP(),
		"billing.disable_batch_update",
		map[string]interface{}{
			"pending_before": pendingBefore,
			"pending_after":  pendingAfter,
		},
		map[string]interface{}{
			"operator_id": c.GetInt("id"),
		},
		nil,
	)

	common.ApiSuccess(c, gin.H{
		"status":         buildBillingSafetyStatus(),
		"pending_before": pendingBefore,
		"pending_after":  pendingAfter,
		"restart_note":   "If BATCH_UPDATE_ENABLED=true is still set in the process environment, this database option keeps batch updates disabled after restart until changed again.",
	})
}

func EnableBatchUpdate(c *gin.Context) {
	pendingBefore := model.PendingBatchUpdateRecords()
	if err := model.UpdateOption(batchUpdateEnabledOptionKey, "true"); err != nil {
		common.ApiError(c, err)
		return
	}
	model.InitBatchUpdater()

	model.RecordOperationAuditLog(
		c.GetInt("id"),
		"enabled batch quota updates",
		c.ClientIP(),
		"billing.enable_batch_update",
		map[string]interface{}{
			"pending_before": pendingBefore,
			"interval":       common.BatchUpdateInterval,
		},
		map[string]interface{}{
			"operator_id": c.GetInt("id"),
		},
		nil,
	)

	common.ApiSuccess(c, gin.H{
		"status":         buildBillingSafetyStatus(),
		"pending_before": pendingBefore,
		"restart_note":   "BatchUpdateEnabled=true is persisted. The in-process batch updater has been started if it was not already running.",
	})
}

func ScanBillingReconciliationIssues(c *gin.Context) {
	since, _ := strconv.ParseInt(c.Query("since"), 10, 64)
	hours, _ := strconv.Atoi(c.Query("hours"))
	limit, _ := strconv.Atoi(c.Query("limit"))
	if hours > 0 {
		since = time.Now().Add(-time.Duration(hours) * time.Hour).Unix()
	}

	issues, err := service.ScanBillingReconciliationIssues(service.BillingReconciliationOptions{
		Since:     since,
		Limit:     limit,
		IssueType: c.Query("issue"),
	})
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, gin.H{
		"issues": issues,
		"count":  len(issues),
		"since":  since,
		"limit":  normalizeBillingReconciliationLimitForResponse(limit),
	})
}

func RepairBillingReconciliationIssue(c *gin.Context) {
	var req billingReconciliationRepairRequest
	if err := common.DecodeJson(c.Request.Body, &req); err != nil {
		common.ApiErrorMsg(c, "无效的参数")
		return
	}
	result := service.RepairBillingReconciliationIssue(c.Request.Context(), req.Issue, service.BillingRepairOptions{DryRun: req.DryRun})
	if result.Error != "" {
		common.ApiErrorMsg(c, result.Error)
		return
	}

	model.RecordOperationAuditLog(
		c.GetInt("id"),
		"billing reconciliation repair requested",
		c.ClientIP(),
		"billing.reconciliation_repair",
		map[string]interface{}{
			"issue_type": result.Issue.Type,
			"task_id":    result.Issue.TaskID,
			"task_db_id": result.Issue.TaskDBID,
			"repaired":   result.Repaired,
			"dry_run":    result.DryRun,
		},
		map[string]interface{}{
			"operator_id": c.GetInt("id"),
		},
		nil,
	)

	common.ApiSuccess(c, result)
}

func buildBillingSafetyStatus() gin.H {
	return gin.H{
		"batch_update_enabled":          common.BatchUpdateEnabled,
		"batch_update_env_enabled":      batchUpdateEnvEnabled(),
		"batch_update_pending_records":  model.PendingBatchUpdateRecords(),
		"batch_update_interval_seconds": common.BatchUpdateInterval,
		"production_like":               common.IsProductionLike(),
		"recommended_batch_update":      false,
		"issue_types": []string{
			service.BillingReconciliationIssueTaskBillingIncident,
			service.BillingReconciliationIssueFailureMissingRefund,
			service.BillingReconciliationIssueSuccessInvalidQuota,
		},
	}
}

func batchUpdateEnvEnabled() bool {
	envValue := strings.TrimSpace(os.Getenv("BATCH_UPDATE_ENABLED"))
	if envValue == "" {
		return false
	}
	enabled, err := strconv.ParseBool(envValue)
	return err == nil && enabled
}

func normalizeBillingReconciliationLimitForResponse(limit int) int {
	if limit <= 0 || limit > 1000 {
		return 200
	}
	return limit
}
