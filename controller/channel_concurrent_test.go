package controller

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func setupChannelControllerConcurrentTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	gin.SetMode(gin.TestMode)
	originalMainDatabaseType := common.MainDatabaseType()
	originalLogDatabaseType := common.LogDatabaseType()
	common.SetDatabaseTypes(common.DatabaseTypeSQLite, common.DatabaseTypeSQLite)
	common.RedisEnabled = false

	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", strings.ReplaceAll(t.Name(), "/", "_"))
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	require.NoError(t, err)
	model.DB = db
	model.LOG_DB = db
	require.NoError(t, db.AutoMigrate(&model.Channel{}, &model.Ability{}, &model.Log{}))

	t.Cleanup(func() {
		sqlDB, err := db.DB()
		if err == nil {
			_ = sqlDB.Close()
		}
		common.SetDatabaseTypes(originalMainDatabaseType, originalLogDatabaseType)
	})

	return db
}

func newChannelUpdateContext(t *testing.T, payload map[string]any) (*gin.Context, *httptest.ResponseRecorder) {
	t.Helper()

	body, err := common.Marshal(payload)
	require.NoError(t, err)

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPut, "/api/channel/", bytes.NewReader(body))
	ctx.Request.Header.Set("Content-Type", "application/json")
	ctx.Set("id", 1)
	ctx.Set("username", "admin")
	ctx.Set("role", common.RoleRootUser)
	return ctx, recorder
}

func seedChannelWithConcurrentLimit(t *testing.T, limit int) model.Channel {
	t.Helper()
	channel := model.Channel{
		Name:                  "channel-concurrent-controller-test",
		Models:                "gpt-4",
		Group:                 "default",
		Status:                common.ChannelStatusEnabled,
		MaxConcurrentRequests: &limit,
	}
	require.NoError(t, model.DB.Create(&channel).Error)
	return channel
}

func TestUpdateChannelCanClearMaxConcurrentRequests(t *testing.T) {
	setupChannelControllerConcurrentTestDB(t)
	channel := seedChannelWithConcurrentLimit(t, 3)

	ctx, recorder := newChannelUpdateContext(t, map[string]any{
		"id":                      channel.Id,
		"name":                    channel.Name,
		"models":                  channel.Models,
		"group":                   channel.Group,
		"max_concurrent_requests": nil,
	})

	UpdateChannel(ctx)

	require.Equal(t, http.StatusOK, recorder.Code)
	var updated model.Channel
	require.NoError(t, model.DB.First(&updated, channel.Id).Error)
	require.Nil(t, updated.MaxConcurrentRequests)
}

func TestUpdateChannelPreservesMaxConcurrentRequestsWhenFieldMissing(t *testing.T) {
	setupChannelControllerConcurrentTestDB(t)
	channel := seedChannelWithConcurrentLimit(t, 4)

	ctx, recorder := newChannelUpdateContext(t, map[string]any{
		"id":     channel.Id,
		"name":   channel.Name,
		"models": channel.Models,
		"group":  channel.Group,
	})

	UpdateChannel(ctx)

	require.Equal(t, http.StatusOK, recorder.Code)
	var updated model.Channel
	require.NoError(t, model.DB.First(&updated, channel.Id).Error)
	require.NotNil(t, updated.MaxConcurrentRequests)
	require.Equal(t, 4, *updated.MaxConcurrentRequests)
}
