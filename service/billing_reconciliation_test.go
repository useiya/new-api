package service

import (
	"context"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestScanBillingReconciliationIssuesFindsTaskBillingIncidentLog(t *testing.T) {
	truncate(t)

	logEntry := &model.Log{
		UserId:    101,
		CreatedAt: common.GetTimestamp(),
		Type:      model.LogTypeError,
		Content:   "异步任务账务部分失败，请人工核对",
		ChannelId: 102,
		TokenId:   103,
		Other: common.MapToJsonStr(map[string]interface{}{
			"task_id": "task_incident",
			"error":   "token quota rollback failed",
		}),
	}
	require.NoError(t, model.LOG_DB.Create(logEntry).Error)

	issues, err := ScanBillingReconciliationIssues(BillingReconciliationOptions{
		Limit:     10,
		IssueType: BillingReconciliationIssueTaskBillingIncident,
	})
	require.NoError(t, err)
	require.Len(t, issues, 1)

	issue := issues[0]
	assert.Equal(t, BillingReconciliationIssueTaskBillingIncident, issue.Type)
	assert.Equal(t, "P1", issue.Severity)
	assert.Equal(t, "task_incident", issue.TaskID)
	assert.Equal(t, logEntry.UserId, issue.UserID)
	assert.Equal(t, logEntry.ChannelId, issue.ChannelID)
	assert.Equal(t, logEntry.TokenId, issue.TokenID)
	assert.Equal(t, logEntry.Id, issue.LogID)
	assert.False(t, issue.Repairable)
	assert.Contains(t, issue.Reason, "token quota rollback failed")
}

func TestScanBillingReconciliationIssuesFindsFailedTaskMissingRefund(t *testing.T) {
	truncate(t)

	const userID, tokenID, channelID = 201, 201, 201
	seedUser(t, userID, 10000)
	seedToken(t, tokenID, userID, "sk-reconcile-scan", 5000)
	seedChannel(t, channelID)

	task := makeTask(userID, channelID, 1200, tokenID, BillingSourceWallet, 0)
	task.TaskID = "task_missing_refund_scan"
	task.Status = model.TaskStatus(model.TaskStatusFailure)
	task.FinishTime = common.GetTimestamp()
	require.NoError(t, model.DB.Create(task).Error)

	issues, err := ScanBillingReconciliationIssues(BillingReconciliationOptions{
		Limit:     10,
		IssueType: BillingReconciliationIssueFailureMissingRefund,
	})
	require.NoError(t, err)
	require.Len(t, issues, 1)

	issue := issues[0]
	assert.Equal(t, BillingReconciliationIssueFailureMissingRefund, issue.Type)
	assert.Equal(t, task.TaskID, issue.TaskID)
	assert.Equal(t, task.ID, issue.TaskDBID)
	assert.Equal(t, task.Quota, issue.Quota)
	assert.Equal(t, BillingSourceWallet, issue.BillingSource)
	assert.True(t, issue.Repairable)

	model.RecordTaskBillingLog(model.RecordTaskBillingLogParams{
		UserId:    userID,
		LogType:   model.LogTypeRefund,
		Content:   "already refunded",
		ChannelId: channelID,
		ModelName: "test-model",
		Quota:     task.Quota,
		TokenId:   tokenID,
		Group:     "default",
		Other: map[string]interface{}{
			"task_id": task.TaskID,
		},
	})

	issues, err = ScanBillingReconciliationIssues(BillingReconciliationOptions{
		Limit:     10,
		IssueType: BillingReconciliationIssueFailureMissingRefund,
	})
	require.NoError(t, err)
	assert.Empty(t, issues)
}

func TestScanBillingReconciliationIssuesDoesNotAutoRepairMissingBillingMetadata(t *testing.T) {
	truncate(t)

	const userID, channelID = 202, 202
	seedUser(t, userID, 10000)
	seedChannel(t, channelID)

	task := makeTask(userID, channelID, 900, 0, "", 0)
	task.TaskID = "task_missing_billing_metadata"
	task.Status = model.TaskStatus(model.TaskStatusFailure)
	task.FinishTime = common.GetTimestamp()
	require.NoError(t, model.DB.Create(task).Error)

	issues, err := ScanBillingReconciliationIssues(BillingReconciliationOptions{
		Limit:     10,
		IssueType: BillingReconciliationIssueFailureMissingRefund,
	})
	require.NoError(t, err)
	require.Len(t, issues, 1)
	assert.False(t, issues[0].Repairable)
	assert.Contains(t, issues[0].Reason, "manual review required")

	result := RepairBillingReconciliationIssue(context.Background(), issues[0], BillingRepairOptions{})
	assert.False(t, result.Repaired)
	assert.Equal(t, "issue is not repairable automatically", result.Error)
	assert.Equal(t, 10000, getUserQuota(t, userID))
}

func TestRepairFailedTaskMissingRefundRefundsOnce(t *testing.T) {
	truncate(t)
	ctx := context.Background()

	const userID, tokenID, channelID = 203, 203, 203
	const initQuota, tokenRemain, preConsumed = 10000, 5000, 1300
	seedUser(t, userID, initQuota)
	seedToken(t, tokenID, userID, "sk-reconcile-repair", tokenRemain)
	seedChannel(t, channelID)

	task := makeTask(userID, channelID, preConsumed, tokenID, BillingSourceWallet, 0)
	task.TaskID = "task_missing_refund_repair"
	task.Status = model.TaskStatus(model.TaskStatusFailure)
	task.FinishTime = common.GetTimestamp()
	require.NoError(t, model.DB.Create(task).Error)

	issues, err := ScanBillingReconciliationIssues(BillingReconciliationOptions{
		Limit:     10,
		IssueType: BillingReconciliationIssueFailureMissingRefund,
	})
	require.NoError(t, err)
	require.Len(t, issues, 1)

	result := RepairBillingReconciliationIssue(ctx, issues[0], BillingRepairOptions{})
	require.Empty(t, result.Error)
	assert.True(t, result.Repaired)
	assert.Equal(t, initQuota+preConsumed, getUserQuota(t, userID))
	assert.Equal(t, tokenRemain+preConsumed, getTokenRemainQuota(t, tokenID))
	assert.Equal(t, int64(1), countLogsByType(t, model.LogTypeRefund))
	assert.Equal(t, int64(1), countLogsByType(t, model.LogTypeManage))

	second := RepairBillingReconciliationIssue(ctx, issues[0], BillingRepairOptions{})
	assert.False(t, second.Repaired)
	assert.Empty(t, second.Error)
	assert.Equal(t, initQuota+preConsumed, getUserQuota(t, userID))
	assert.Equal(t, tokenRemain+preConsumed, getTokenRemainQuota(t, tokenID))
	assert.Equal(t, int64(1), countLogsByType(t, model.LogTypeRefund))
}

func TestRepairFailedTaskMissingRefundDryRunDoesNotMutate(t *testing.T) {
	truncate(t)
	ctx := context.Background()

	const userID, tokenID, channelID = 204, 204, 204
	const initQuota, tokenRemain, preConsumed = 10000, 5000, 700
	seedUser(t, userID, initQuota)
	seedToken(t, tokenID, userID, "sk-reconcile-dryrun", tokenRemain)
	seedChannel(t, channelID)

	task := makeTask(userID, channelID, preConsumed, tokenID, BillingSourceWallet, 0)
	task.TaskID = "task_missing_refund_dry_run"
	task.Status = model.TaskStatus(model.TaskStatusFailure)
	task.FinishTime = common.GetTimestamp()
	require.NoError(t, model.DB.Create(task).Error)

	issues, err := ScanBillingReconciliationIssues(BillingReconciliationOptions{
		Limit:     10,
		IssueType: BillingReconciliationIssueFailureMissingRefund,
	})
	require.NoError(t, err)
	require.Len(t, issues, 1)

	result := RepairBillingReconciliationIssue(ctx, issues[0], BillingRepairOptions{DryRun: true})
	assert.False(t, result.Repaired)
	assert.True(t, result.DryRun)
	assert.Empty(t, result.Error)
	assert.Equal(t, initQuota, getUserQuota(t, userID))
	assert.Equal(t, tokenRemain, getTokenRemainQuota(t, tokenID))
	assert.Equal(t, int64(0), countLogs(t))
}

func TestScanBillingReconciliationIssuesFindsSuccessfulTaskWithNegativeQuota(t *testing.T) {
	truncate(t)

	const userID, channelID = 205, 205
	seedUser(t, userID, 10000)
	seedChannel(t, channelID)

	task := makeTask(userID, channelID, -1, 0, BillingSourceWallet, 0)
	task.TaskID = "task_success_negative_quota"
	task.Status = model.TaskStatus(model.TaskStatusSuccess)
	task.FinishTime = common.GetTimestamp()
	require.NoError(t, model.DB.Create(task).Error)

	issues, err := ScanBillingReconciliationIssues(BillingReconciliationOptions{
		Limit:     10,
		IssueType: BillingReconciliationIssueSuccessInvalidQuota,
	})
	require.NoError(t, err)
	require.Len(t, issues, 1)
	assert.Equal(t, BillingReconciliationIssueSuccessInvalidQuota, issues[0].Type)
	assert.Equal(t, task.TaskID, issues[0].TaskID)
	assert.False(t, issues[0].Repairable)
}

func TestScanBillingReconciliationIssuesRejectsUnknownFilter(t *testing.T) {
	truncate(t)

	issues, err := ScanBillingReconciliationIssues(BillingReconciliationOptions{IssueType: "unknown_issue"})
	require.Error(t, err)
	assert.Nil(t, issues)
	assert.Contains(t, err.Error(), "unknown billing reconciliation issue type")
}
