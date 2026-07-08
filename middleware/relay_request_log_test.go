package middleware

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func setupRelayRequestLogTest(t *testing.T) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	oldDB := model.DB
	oldLogDB := model.LOG_DB
	oldRedisEnabled := common.RedisEnabled
	oldDataExportEnabled := common.DataExportEnabled
	oldErrorLogEnabled := constant.ErrorLogEnabled

	dbName := strings.ReplaceAll(t.Name(), "/", "_")
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s_db?mode=memory&cache=shared", dbName)), &gorm.Config{})
	require.NoError(t, err)
	logDB, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s_log?mode=memory&cache=shared", dbName)), &gorm.Config{})
	require.NoError(t, err)

	require.NoError(t, db.AutoMigrate(&model.User{}))
	require.NoError(t, logDB.AutoMigrate(&model.Log{}))
	require.NoError(t, db.Create(&model.User{
		Id:          7,
		Username:    "relay-user",
		Password:    "password123",
		DisplayName: "relay-user",
		Role:        common.RoleCommonUser,
		Status:      common.UserStatusEnabled,
	}).Error)

	model.DB = db
	model.LOG_DB = logDB
	common.RedisEnabled = false
	common.DataExportEnabled = false
	constant.ErrorLogEnabled = true

	t.Cleanup(func() {
		model.DB = oldDB
		model.LOG_DB = oldLogDB
		common.RedisEnabled = oldRedisEnabled
		common.DataExportEnabled = oldDataExportEnabled
		constant.ErrorLogEnabled = oldErrorLogEnabled
		if sqlDB, dbErr := db.DB(); dbErr == nil {
			_ = sqlDB.Close()
		}
		if sqlDB, dbErr := logDB.DB(); dbErr == nil {
			_ = sqlDB.Close()
		}
	})
}

func setAuthenticatedRelayContext(c *gin.Context) {
	c.Set("id", 7)
	c.Set("username", "relay-user")
	c.Set("token_id", 11)
	c.Set("token_name", "relay-token")
	c.Set("group", "default")
}

func TestRelayRequestLogFallbackRecordsAuthenticatedRejectedRequest(t *testing.T) {
	setupRelayRequestLogTest(t)

	router := gin.New()
	router.Use(RelayRequestLogFallback())
	router.Use(func(c *gin.Context) {
		setAuthenticatedRelayContext(c)
		c.Next()
	})
	router.GET("/v1/chat/completions", func(c *gin.Context) {
		c.JSON(http.StatusTooManyRequests, gin.H{
			"error": gin.H{"message": "limited"},
		})
	})

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/v1/chat/completions", nil))
	require.Equal(t, http.StatusTooManyRequests, recorder.Code)

	var logs []model.Log
	require.NoError(t, model.LOG_DB.Find(&logs).Error)
	require.Len(t, logs, 1)
	assert.Equal(t, model.LogTypeError, logs[0].Type)
	assert.Equal(t, 7, logs[0].UserId)
	assert.Equal(t, 11, logs[0].TokenId)
	assert.Contains(t, logs[0].Content, "status 429")
	assert.Contains(t, logs[0].Other, `"route_class":"text"`)
	assert.Contains(t, logs[0].Other, `"status_code":429`)
}

func TestRelayRequestLogFallbackBackfillsUsernameWhenContextMissing(t *testing.T) {
	setupRelayRequestLogTest(t)

	router := gin.New()
	router.Use(RelayRequestLogFallback())
	router.Use(func(c *gin.Context) {
		c.Set("id", 7)
		c.Set("token_id", 11)
		c.Set("token_name", "relay-token")
		c.Set("group", "default")
		c.Next()
	})
	router.GET("/v1/chat/completions", func(c *gin.Context) {
		c.JSON(http.StatusForbidden, gin.H{
			"error": gin.H{"message": "forbidden"},
		})
	})

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/v1/chat/completions", nil))
	require.Equal(t, http.StatusForbidden, recorder.Code)

	var log model.Log
	require.NoError(t, model.LOG_DB.First(&log).Error)
	assert.Equal(t, model.LogTypeError, log.Type)
	assert.Equal(t, 7, log.UserId)
	assert.Equal(t, "relay-user", log.Username)
	assert.Contains(t, log.Content, "status 403")
}

func TestRelayRequestLogFallbackUsesRejectReason(t *testing.T) {
	setupRelayRequestLogTest(t)

	router := gin.New()
	router.Use(RelayRequestLogFallback())
	router.Use(func(c *gin.Context) {
		setAuthenticatedRelayContext(c)
		common.SetContextKey(c, constant.ContextKeyRelayRequestRejectReason, "status_code=403, 用户额度不足")
		c.Next()
	})
	router.GET("/v1/chat/completions", func(c *gin.Context) {
		c.JSON(http.StatusForbidden, gin.H{
			"error": gin.H{"message": "forbidden"},
		})
	})

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/v1/chat/completions", nil))
	require.Equal(t, http.StatusForbidden, recorder.Code)

	var log model.Log
	require.NoError(t, model.LOG_DB.First(&log).Error)
	assert.Equal(t, model.LogTypeError, log.Type)
	assert.Contains(t, log.Content, "用户额度不足")
	assert.NotContains(t, log.Content, "status 403 Forbidden")
}

func TestRelayRequestLogFallbackDoesNotDuplicateExistingErrorLog(t *testing.T) {
	setupRelayRequestLogTest(t)

	router := gin.New()
	router.Use(RelayRequestLogFallback())
	router.Use(func(c *gin.Context) {
		setAuthenticatedRelayContext(c)
		c.Next()
	})
	router.GET("/v1/chat/completions", func(c *gin.Context) {
		model.RecordErrorLog(
			c,
			7,
			0,
			"gpt-test",
			"relay-token",
			"upstream rate limited",
			11,
			0,
			false,
			"default",
			map[string]interface{}{"status_code": http.StatusTooManyRequests},
		)
		c.JSON(http.StatusTooManyRequests, gin.H{
			"error": gin.H{"message": "limited"},
		})
	})

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/v1/chat/completions", nil))
	require.Equal(t, http.StatusTooManyRequests, recorder.Code)

	var count int64
	require.NoError(t, model.LOG_DB.Model(&model.Log{}).Count(&count).Error)
	assert.Equal(t, int64(1), count)
}
