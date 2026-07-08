package model

import (
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func setupLogUsernameBackfillTest(t *testing.T) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	oldDB := DB
	oldLogDB := LOG_DB
	oldRedisEnabled := common.RedisEnabled
	oldDataExportEnabled := common.DataExportEnabled
	oldLogConsumeEnabled := common.LogConsumeEnabled

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	logDB, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	require.NoError(t, db.AutoMigrate(&User{}))
	require.NoError(t, logDB.AutoMigrate(&Log{}))
	require.NoError(t, db.Create(&User{
		Id:          9,
		Username:    "consume-user",
		Password:    "password123",
		DisplayName: "consume-user",
		Role:        common.RoleCommonUser,
		Status:      common.UserStatusEnabled,
	}).Error)

	DB = db
	LOG_DB = logDB
	common.RedisEnabled = false
	common.DataExportEnabled = false
	common.LogConsumeEnabled = true

	t.Cleanup(func() {
		DB = oldDB
		LOG_DB = oldLogDB
		common.RedisEnabled = oldRedisEnabled
		common.DataExportEnabled = oldDataExportEnabled
		common.LogConsumeEnabled = oldLogConsumeEnabled
		if sqlDB, dbErr := db.DB(); dbErr == nil {
			_ = sqlDB.Close()
		}
		if sqlDB, dbErr := logDB.DB(); dbErr == nil {
			_ = sqlDB.Close()
		}
	})
}

func TestRecordConsumeLogBackfillsUsernameWhenContextMissing(t *testing.T) {
	setupLogUsernameBackfillTest(t)

	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	RecordConsumeLog(ctx, 9, RecordConsumeLogParams{
		ChannelId:        1,
		PromptTokens:     10,
		CompletionTokens: 20,
		ModelName:        "gpt-test",
		TokenName:        "consume-token",
		Quota:            42,
		Content:          "consume test",
		TokenId:          12,
		UseTimeSeconds:   1,
		Group:            "default",
	})

	var log Log
	require.NoError(t, LOG_DB.First(&log).Error)
	assert.Equal(t, LogTypeConsume, log.Type)
	assert.Equal(t, 9, log.UserId)
	assert.Equal(t, "consume-user", log.Username)
}

func TestApplyLogTypeFilter(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&Log{}))

	fixtures := []*Log{
		{Type: LogTypeUnknown, UserId: 1, CreatedAt: 0, Content: "unknown"},
		{Type: LogTypeTopup, UserId: 1, CreatedAt: 1, Content: "topup"},
		{Type: LogTypeConsume, UserId: 1, CreatedAt: 1, Content: "consume"},
		{Type: LogTypeError, UserId: 1, CreatedAt: 2, Content: "error"},
		{Type: LogTypeManage, UserId: 1, CreatedAt: 3, Content: "manage"},
		{Type: LogTypeSystem, UserId: 1, CreatedAt: 3, Content: "system"},
		{Type: LogTypeRefund, UserId: 1, CreatedAt: 4, Content: "refund"},
		{Type: LogTypeLogin, UserId: 1, CreatedAt: 5, Content: "login"},
	}
	for _, fixture := range fixtures {
		require.NoError(t, db.Create(fixture).Error)
	}

	tests := []struct {
		name           string
		logType        int
		excludeLogType int
		requestMode    string
		wantCount      int64
	}{
		{
			name:           "request mode includes consume and error",
			logType:        LogTypeUnset,
			excludeLogType: LogTypeUnset,
			requestMode:    LogRequestModeRequest,
			wantCount:      2,
		},
		{
			name:           "non request mode includes known non request types",
			logType:        LogTypeUnset,
			excludeLogType: LogTypeUnset,
			requestMode:    LogRequestModeNonRequest,
			wantCount:      6,
		},
		{
			name:           "explicit type overrides request mode",
			logType:        LogTypeSystem,
			excludeLogType: LogTypeUnset,
			requestMode:    LogRequestModeRequest,
			wantCount:      1,
		},
		{
			name:           "exclude type is applied within request mode",
			logType:        LogTypeUnset,
			excludeLogType: LogTypeSystem,
			requestMode:    LogRequestModeNonRequest,
			wantCount:      5,
		},
		{
			name:           "explicit unknown type filters unknown logs",
			logType:        LogTypeUnknown,
			excludeLogType: LogTypeUnset,
			requestMode:    LogRequestModeNonRequest,
			wantCount:      1,
		},
		{
			name:           "non request mode can exclude login logs",
			logType:        LogTypeUnset,
			excludeLogType: LogTypeLogin,
			requestMode:    LogRequestModeNonRequest,
			wantCount:      5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var count int64
			tx := applyLogTypeFilter(db.Model(&Log{}), tt.logType, tt.excludeLogType, tt.requestMode)
			require.NoError(t, tx.Count(&count).Error)
			assert.Equal(t, tt.wantCount, count)
		})
	}
}

func TestApplyLogTypeFilterNonRequestUsesPositiveTypeList(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	sql := db.ToSQL(func(tx *gorm.DB) *gorm.DB {
		return applyLogTypeFilter(tx.Model(&Log{}), LogTypeUnset, LogTypeUnset, LogRequestModeNonRequest).Find(&[]Log{})
	})

	assert.NotContains(t, sql, "NOT IN")
	assert.Contains(t, sql, " IN ")
}

func TestLogAutoMigrateCreatesRequestModeIndexes(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&Log{}))

	assert.True(t, db.Migrator().HasIndex(&Log{}, "idx_logs_type_created_at_id"))
	assert.True(t, db.Migrator().HasIndex(&Log{}, "idx_logs_user_type_id"))
}
