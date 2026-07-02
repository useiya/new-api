package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/model"
)

const (
	BillingReconciliationIssueTaskBillingIncident  = "task_billing_incident"
	BillingReconciliationIssueFailureMissingRefund = "task_failure_missing_refund"
	BillingReconciliationIssueSuccessInvalidQuota  = "task_success_invalid_quota"
)

type BillingReconciliationOptions struct {
	Since     int64
	Limit     int
	IssueType string
}

type BillingRepairOptions struct {
	DryRun bool
}

type BillingReconciliationIssue struct {
	Type           string           `json:"type"`
	Severity       string           `json:"severity"`
	TaskID         string           `json:"task_id,omitempty"`
	TaskDBID       int64            `json:"task_db_id,omitempty"`
	UserID         int              `json:"user_id,omitempty"`
	ChannelID      int              `json:"channel_id,omitempty"`
	TokenID        int              `json:"token_id,omitempty"`
	Quota          int              `json:"quota,omitempty"`
	Status         model.TaskStatus `json:"status,omitempty"`
	LogID          int              `json:"log_id,omitempty"`
	CreatedAt      int64            `json:"created_at,omitempty"`
	BillingSource  string           `json:"billing_source,omitempty"`
	SubscriptionID int              `json:"subscription_id,omitempty"`
	Reason         string           `json:"reason"`
	Repairable     bool             `json:"repairable"`
}

type BillingRepairResult struct {
	Issue    BillingReconciliationIssue `json:"issue"`
	Repaired bool                       `json:"repaired"`
	DryRun   bool                       `json:"dry_run"`
	Error    string                     `json:"error,omitempty"`
}

func normalizeBillingReconciliationOptions(opts BillingReconciliationOptions) BillingReconciliationOptions {
	if opts.Limit <= 0 || opts.Limit > 1000 {
		opts.Limit = 200
	}
	opts.IssueType = strings.TrimSpace(opts.IssueType)
	return opts
}

func shouldIncludeBillingIssue(issueType string, filter string) bool {
	return filter == "" || filter == issueType
}

func validBillingIssueFilter(issueType string) bool {
	switch issueType {
	case "",
		BillingReconciliationIssueTaskBillingIncident,
		BillingReconciliationIssueFailureMissingRefund,
		BillingReconciliationIssueSuccessInvalidQuota:
		return true
	default:
		return false
	}
}

func ScanBillingReconciliationIssues(opts BillingReconciliationOptions) ([]BillingReconciliationIssue, error) {
	opts = normalizeBillingReconciliationOptions(opts)
	if !validBillingIssueFilter(opts.IssueType) {
		return nil, fmt.Errorf("unknown billing reconciliation issue type %q", opts.IssueType)
	}

	issues := make([]BillingReconciliationIssue, 0)

	if shouldIncludeBillingIssue(BillingReconciliationIssueTaskBillingIncident, opts.IssueType) {
		incidentIssues, err := scanTaskBillingIncidentLogs(opts)
		if err != nil {
			return nil, err
		}
		issues = append(issues, incidentIssues...)
	}

	if shouldIncludeBillingIssue(BillingReconciliationIssueFailureMissingRefund, opts.IssueType) {
		missingRefundIssues, err := scanFailedTasksMissingRefund(opts)
		if err != nil {
			return nil, err
		}
		issues = append(issues, missingRefundIssues...)
	}

	if shouldIncludeBillingIssue(BillingReconciliationIssueSuccessInvalidQuota, opts.IssueType) {
		invalidQuotaIssues, err := scanSuccessfulTasksWithInvalidQuota(opts)
		if err != nil {
			return nil, err
		}
		issues = append(issues, invalidQuotaIssues...)
	}

	if len(issues) > opts.Limit {
		issues = issues[:opts.Limit]
	}
	return issues, nil
}

func scanTaskBillingIncidentLogs(opts BillingReconciliationOptions) ([]BillingReconciliationIssue, error) {
	query := model.LOG_DB.Model(&model.Log{}).
		Where("type = ?", model.LogTypeError).
		Where("content = ?", "异步任务账务部分失败，请人工核对").
		Order("id desc").
		Limit(opts.Limit)
	if opts.Since > 0 {
		query = query.Where("created_at >= ?", opts.Since)
	}

	var logs []model.Log
	if err := query.Find(&logs).Error; err != nil {
		return nil, err
	}

	issues := make([]BillingReconciliationIssue, 0, len(logs))
	for _, logEntry := range logs {
		other := map[string]interface{}{}
		_ = common.UnmarshalJsonStr(logEntry.Other, &other)
		taskID, _ := other["task_id"].(string)
		reason := logEntry.Content
		if errText, ok := other["error"].(string); ok && errText != "" {
			reason = fmt.Sprintf("%s: %s", reason, errText)
		}
		issues = append(issues, BillingReconciliationIssue{
			Type:       BillingReconciliationIssueTaskBillingIncident,
			Severity:   "P1",
			TaskID:     taskID,
			UserID:     logEntry.UserId,
			ChannelID:  logEntry.ChannelId,
			TokenID:    logEntry.TokenId,
			LogID:      logEntry.Id,
			CreatedAt:  logEntry.CreatedAt,
			Reason:     reason,
			Repairable: false,
		})
	}
	return issues, nil
}

func scanFailedTasksMissingRefund(opts BillingReconciliationOptions) ([]BillingReconciliationIssue, error) {
	query := model.DB.Model(&model.Task{}).
		Where("status = ?", model.TaskStatusFailure).
		Where("quota > ?", 0).
		Order("id desc").
		Limit(opts.Limit)
	if opts.Since > 0 {
		query = query.Where("finish_time >= ? OR updated_at >= ? OR created_at >= ?", opts.Since, opts.Since, opts.Since)
	}

	var tasks []model.Task
	if err := query.Find(&tasks).Error; err != nil {
		return nil, err
	}

	issues := make([]BillingReconciliationIssue, 0, len(tasks))
	for i := range tasks {
		task := tasks[i]
		hasRefund, err := hasTaskBillingLog(task.TaskID, model.LogTypeRefund)
		if err != nil {
			return nil, err
		}
		if hasRefund {
			continue
		}
		repairable := failedTaskMissingRefundRepairable(&task)
		reason := "failed async task still has positive quota and no refund log"
		if !repairable {
			reason += "; missing explicit billing source metadata, manual review required"
		}
		issues = append(issues, BillingReconciliationIssue{
			Type:           BillingReconciliationIssueFailureMissingRefund,
			Severity:       "P1",
			TaskID:         task.TaskID,
			TaskDBID:       task.ID,
			UserID:         task.UserId,
			ChannelID:      task.ChannelId,
			TokenID:        task.PrivateData.TokenId,
			Quota:          task.Quota,
			Status:         task.Status,
			CreatedAt:      task.CreatedAt,
			BillingSource:  task.PrivateData.BillingSource,
			SubscriptionID: task.PrivateData.SubscriptionId,
			Reason:         reason,
			Repairable:     repairable,
		})
	}
	return issues, nil
}

func failedTaskMissingRefundRepairable(task *model.Task) bool {
	switch task.PrivateData.BillingSource {
	case BillingSourceWallet:
		return true
	case BillingSourceSubscription:
		return task.PrivateData.SubscriptionId > 0
	default:
		return false
	}
}

func scanSuccessfulTasksWithInvalidQuota(opts BillingReconciliationOptions) ([]BillingReconciliationIssue, error) {
	query := model.DB.Model(&model.Task{}).
		Where("status = ?", model.TaskStatusSuccess).
		Where("quota < ?", 0).
		Order("id desc").
		Limit(opts.Limit)
	if opts.Since > 0 {
		query = query.Where("finish_time >= ? OR updated_at >= ? OR created_at >= ?", opts.Since, opts.Since, opts.Since)
	}

	var tasks []model.Task
	if err := query.Find(&tasks).Error; err != nil {
		return nil, err
	}

	issues := make([]BillingReconciliationIssue, 0, len(tasks))
	for _, task := range tasks {
		issues = append(issues, BillingReconciliationIssue{
			Type:       BillingReconciliationIssueSuccessInvalidQuota,
			Severity:   "P1",
			TaskID:     task.TaskID,
			TaskDBID:   task.ID,
			UserID:     task.UserId,
			ChannelID:  task.ChannelId,
			TokenID:    task.PrivateData.TokenId,
			Quota:      task.Quota,
			Status:     task.Status,
			CreatedAt:  task.CreatedAt,
			Reason:     "successful async task has negative quota",
			Repairable: false,
		})
	}
	return issues, nil
}

func hasTaskBillingLog(taskID string, logType int) (bool, error) {
	if taskID == "" {
		return false, nil
	}
	encodedTaskID, err := common.Marshal(taskID)
	if err != nil {
		return false, err
	}
	pattern := "%" + escapeBillingReconciliationLikeLiteral(fmt.Sprintf(`"task_id":%s`, encodedTaskID)) + "%"
	var count int64
	err = model.LOG_DB.Model(&model.Log{}).
		Where("type = ?", logType).
		Where("other LIKE ? ESCAPE '!'", pattern).
		Count(&count).Error
	return count > 0, err
}

func escapeBillingReconciliationLikeLiteral(input string) string {
	input = strings.ReplaceAll(input, "!", "!!")
	input = strings.ReplaceAll(input, "%", "!%")
	input = strings.ReplaceAll(input, "_", "!_")
	return input
}

func RepairBillingReconciliationIssue(ctx context.Context, issue BillingReconciliationIssue, opts BillingRepairOptions) BillingRepairResult {
	result := BillingRepairResult{Issue: issue, DryRun: opts.DryRun}
	if !issue.Repairable {
		result.Error = "issue is not repairable automatically"
		return result
	}
	if opts.DryRun {
		return result
	}
	switch issue.Type {
	case BillingReconciliationIssueFailureMissingRefund:
		return repairFailedTaskMissingRefund(ctx, issue, result)
	default:
		result.Error = "unsupported repair type"
		return result
	}
}

func repairFailedTaskMissingRefund(ctx context.Context, issue BillingReconciliationIssue, result BillingRepairResult) BillingRepairResult {
	var task model.Task
	if err := model.DB.Where("id = ? AND task_id = ?", issue.TaskDBID, issue.TaskID).First(&task).Error; err != nil {
		result.Error = err.Error()
		return result
	}
	if task.Status != model.TaskStatusFailure || task.Quota <= 0 {
		result.Error = "task is no longer a failed positive-quota task"
		return result
	}
	if !failedTaskMissingRefundRepairable(&task) {
		result.Error = "task lacks explicit billing source metadata"
		return result
	}
	hasRefund, err := hasTaskBillingLog(task.TaskID, model.LogTypeRefund)
	if err != nil {
		result.Error = err.Error()
		return result
	}
	if hasRefund {
		return result
	}

	RefundTaskQuota(ctx, &task, "billing reconciliation repair: missing failure refund")
	model.RecordTaskBillingLog(model.RecordTaskBillingLogParams{
		UserId:    task.UserId,
		LogType:   model.LogTypeManage,
		Content:   "billing reconciliation repair applied",
		ChannelId: task.ChannelId,
		ModelName: taskModelName(&task),
		Quota:     0,
		TokenId:   task.PrivateData.TokenId,
		Group:     task.Group,
		Other: map[string]interface{}{
			"task_id":     task.TaskID,
			"operation":   "repair_missing_failure_refund",
			"repaired_by": "billing_reconciliation",
		},
	})
	logger.LogInfo(ctx, fmt.Sprintf("billing reconciliation repaired missing failure refund for task %s", task.TaskID))
	result.Repaired = true
	return result
}
