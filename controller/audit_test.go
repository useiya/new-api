package controller

import (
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

func setupAuditControllerTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open("file:"+strings.ReplaceAll(t.Name(), "/", "_")+"?mode=memory&cache=shared"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.User{}, &model.Log{}))

	previousDB := model.DB
	previousLogDB := model.LOG_DB
	previousMainDBType := common.MainDatabaseType()
	previousLogDBType := common.LogDatabaseType()
	previousRedisEnabled := common.RedisEnabled

	model.DB = db
	model.LOG_DB = db
	common.SetDatabaseTypes(common.DatabaseTypeSQLite, common.DatabaseTypeSQLite)
	common.RedisEnabled = false

	t.Cleanup(func() {
		sqlDB, err := db.DB()
		if err == nil {
			_ = sqlDB.Close()
		}
		model.DB = previousDB
		model.LOG_DB = previousLogDB
		common.SetDatabaseTypes(previousMainDBType, previousLogDBType)
		common.RedisEnabled = previousRedisEnabled
	})

	return db
}

func TestRecordManageAuditForBelongsToTargetUser(t *testing.T) {
	db := setupAuditControllerTestDB(t)
	require.NoError(t, db.Create(&model.User{Id: 10, Username: "admin_user", Role: common.RoleAdminUser, AffCode: "admin-aff"}).Error)
	require.NoError(t, db.Create(&model.User{Id: 20, Username: "target_user", Role: common.RoleCommonUser, AffCode: "target-aff"}).Error)

	gin.SetMode(gin.TestMode)
	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/user/manage", nil)
	ctx.Request.RemoteAddr = "127.0.0.1:12345"
	ctx.Set("id", 10)
	ctx.Set("username", "admin_user")
	ctx.Set("role", common.RoleAdminUser)

	recordManageAuditFor(ctx, 20, "user.quota_add", map[string]interface{}{
		"quota": "$1.00",
	})

	var log model.Log
	require.NoError(t, db.First(&log).Error)
	require.Equal(t, 20, log.UserId)
	require.Equal(t, "target_user", log.Username)
	require.Equal(t, model.LogTypeManage, log.Type)

	other, err := common.StrToMap(log.Other)
	require.NoError(t, err)
	op, ok := other["op"].(map[string]interface{})
	require.True(t, ok)
	require.Equal(t, "user.quota_add", op["action"])
	params, ok := op["params"].(map[string]interface{})
	require.True(t, ok)
	require.Equal(t, float64(20), params["target_user_id"])

	adminInfo, ok := other["admin_info"].(map[string]interface{})
	require.True(t, ok)
	require.Equal(t, float64(10), adminInfo["admin_id"])
	require.Equal(t, "admin_user", adminInfo["admin_username"])

	logs, total, err := model.GetUserLogs(20, model.LogTypeUnset, model.LogTypeUnset, model.LogRequestModeNonRequest, 0, 0, "", "", "", 0, 20, "", "", "")
	require.NoError(t, err)
	require.Equal(t, int64(1), total)
	require.Len(t, logs, 1)
	require.Equal(t, 20, logs[0].UserId)
	require.Equal(t, model.LogTypeManage, logs[0].Type)

	userOther, err := common.StrToMap(logs[0].Other)
	require.NoError(t, err)
	require.NotContains(t, userOther, "admin_info")
	userOp, ok := userOther["op"].(map[string]interface{})
	require.True(t, ok)
	require.Equal(t, "user.quota_add", userOp["action"])
}
