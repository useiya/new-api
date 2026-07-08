package service

import (
	"testing"
	"time"

	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/model"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestDashboardTopUsageStatsUseConsumeLogsFromLogDatabase(t *testing.T) {
	originalLogDB := model.LOG_DB
	logDB, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := logDB.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, logDB.AutoMigrate(&model.Log{}))
	model.LOG_DB = logDB
	t.Cleanup(func() {
		model.LOG_DB = originalLogDB
		_ = sqlDB.Close()
	})

	now := time.Now().Unix()
	yesterday := time.Now().Add(-25 * time.Hour).Unix()
	require.NoError(t, logDB.Create(&[]model.Log{
		{UserId: 1, Username: "alice", Type: model.LogTypeConsume, CreatedAt: now, ModelName: "gpt-4o", Quota: 100},
		{UserId: 1, Username: "alice", Type: model.LogTypeConsume, CreatedAt: now, ModelName: "gpt-4o", Quota: 300},
		{UserId: 2, Username: "bob", Type: model.LogTypeConsume, CreatedAt: now, ModelName: "claude", Quota: 200},
		{UserId: 3, Username: "carol", Type: model.LogTypeTopup, CreatedAt: now, ModelName: "ignored", Quota: 999},
		{UserId: 4, Username: "dave", Type: model.LogTypeConsume, CreatedAt: yesterday, ModelName: "old", Quota: 999},
	}).Error)

	dashboard := &dto.DashboardStats{}

	require.NoError(t, fetchTopModels(dashboard))
	require.NoError(t, fetchTopUsers(dashboard))

	require.Len(t, dashboard.TopModels, 2)
	assert.Equal(t, "gpt-4o", dashboard.TopModels[0].ModelName)
	assert.EqualValues(t, 2, dashboard.TopModels[0].RequestCount)
	assert.EqualValues(t, 400, dashboard.TopModels[0].QuotaUsed)
	assert.Equal(t, "claude", dashboard.TopModels[1].ModelName)

	require.Len(t, dashboard.TopUsers, 2)
	assert.EqualValues(t, 1, dashboard.TopUsers[0].UserId)
	assert.Equal(t, "alice", dashboard.TopUsers[0].Username)
	assert.EqualValues(t, 2, dashboard.TopUsers[0].RequestCount)
	assert.EqualValues(t, 400, dashboard.TopUsers[0].QuotaUsed)
	assert.EqualValues(t, 2, dashboard.TopUsers[1].UserId)
	assert.Equal(t, "bob", dashboard.TopUsers[1].Username)
}

func TestDashboardQuotaStatsTreatUserQuotaAsRemainingQuota(t *testing.T) {
	originalDB := model.DB
	originalLogDB := model.LOG_DB
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, db.AutoMigrate(&model.User{}, &model.Log{}))
	model.DB = db
	model.LOG_DB = db
	t.Cleanup(func() {
		model.DB = originalDB
		model.LOG_DB = originalLogDB
		_ = sqlDB.Close()
	})

	require.NoError(t, db.Create(&[]model.User{
		{Id: 1, Username: "alice", Quota: 70, UsedQuota: 130, AffCode: "alice-code"},
		{Id: 2, Username: "bob", Quota: 30, UsedQuota: 20, AffCode: "bob-code"},
	}).Error)
	require.NoError(t, db.Create(&model.Log{
		UserId: 1, Username: "alice", Type: model.LogTypeConsume, CreatedAt: time.Now().Unix(), Quota: 15,
	}).Error)

	dashboard := &dto.DashboardStats{}

	require.NoError(t, fetchQuotaStats(dashboard))
	assert.EqualValues(t, 100, dashboard.RemainingQuota)
	assert.EqualValues(t, 150, dashboard.UsedQuota)
	assert.EqualValues(t, 250, dashboard.TotalQuota)
	assert.EqualValues(t, 15, dashboard.TodayQuota)
}
