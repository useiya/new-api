package middleware

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func setupTokenReadOnlyTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	gin.SetMode(gin.TestMode)
	common.RedisEnabled = false

	previousMainDBType := common.MainDatabaseType()
	previousLogDBType := common.LogDatabaseType()
	previousSQLitePath := common.SQLitePath
	previousIsMasterNode := common.IsMasterNode
	t.Cleanup(func() {
		common.SetDatabaseTypes(previousMainDBType, previousLogDBType)
		common.SQLitePath = previousSQLitePath
		common.IsMasterNode = previousIsMasterNode
	})
	common.SetDatabaseTypes(common.DatabaseTypeSQLite, common.DatabaseTypeSQLite)
	common.SQLitePath = fmt.Sprintf("file:%s?mode=memory&cache=shared", strings.ReplaceAll(t.Name(), "/", "_"))
	common.IsMasterNode = true
	t.Setenv("SQL_DSN", "local")
	t.Setenv("LOG_SQL_DSN", "")

	require.NoError(t, model.InitDB())
	require.NoError(t, model.InitLogDB())
	db := model.DB

	t.Cleanup(func() {
		sqlDB, err := db.DB()
		if err == nil {
			_ = sqlDB.Close()
		}
	})
	return db
}

func seedReadOnlyToken(t *testing.T, db *gorm.DB, status int, expiredTime int64, remainQuota int, unlimited bool) *model.Token {
	t.Helper()

	user := &model.User{
		Username:    "readonly_user",
		Password:    "readonly-password",
		Role:        common.RoleCommonUser,
		Status:      common.UserStatusEnabled,
		LegacyGroup: "default",
		Quota:       1000,
	}
	require.NoError(t, db.Create(user).Error)

	token := &model.Token{
		UserId:         user.Id,
		Key:            "readonlytokenkey000000000000000000000000000001",
		Status:         status,
		Name:           "readonly-token",
		CreatedTime:    common.GetTimestamp(),
		AccessedTime:   common.GetTimestamp(),
		ExpiredTime:    expiredTime,
		RemainQuota:    remainQuota,
		UnlimitedQuota: unlimited,
		Group:          "default",
	}
	require.NoError(t, db.Create(token).Error)
	return token
}

func performReadOnlyTokenRequest(allowExhausted bool, rawKey string) *httptest.ResponseRecorder {
	router := gin.New()
	router.GET("/readonly", TokenAuthReadOnly(allowExhausted), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"token_id": c.GetInt("token_id"),
			"user_id":  c.GetInt("id"),
		})
	})

	req := httptest.NewRequest(http.MethodGet, "/readonly", nil)
	req.Header.Set("Authorization", "Bearer sk-"+rawKey)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)
	return recorder
}

func TestTokenAuthReadOnlyRejectsDisabledToken(t *testing.T) {
	db := setupTokenReadOnlyTestDB(t)
	token := seedReadOnlyToken(t, db, common.TokenStatusDisabled, -1, 100, false)

	recorder := performReadOnlyTokenRequest(true, token.Key)

	require.Equal(t, http.StatusUnauthorized, recorder.Code)
}

func TestTokenAuthReadOnlyRejectsExpiredToken(t *testing.T) {
	db := setupTokenReadOnlyTestDB(t)
	token := seedReadOnlyToken(t, db, common.TokenStatusEnabled, common.GetTimestamp()-1, 100, false)

	recorder := performReadOnlyTokenRequest(true, token.Key)

	require.Equal(t, http.StatusUnauthorized, recorder.Code)
	var reloaded model.Token
	require.NoError(t, db.First(&reloaded, token.Id).Error)
	require.Equal(t, common.TokenStatusExpired, reloaded.Status)
}

func TestTokenAuthReadOnlyAllowsExhaustedOnlyWhenExplicit(t *testing.T) {
	db := setupTokenReadOnlyTestDB(t)
	token := seedReadOnlyToken(t, db, common.TokenStatusExhausted, -1, 0, false)

	usageRecorder := performReadOnlyTokenRequest(true, token.Key)
	logRecorder := performReadOnlyTokenRequest(false, token.Key)

	require.Equal(t, http.StatusOK, usageRecorder.Code)
	require.Equal(t, http.StatusUnauthorized, logRecorder.Code)
}

func TestTokenAuthReadOnlyMarksZeroQuotaEnabledTokenExhausted(t *testing.T) {
	db := setupTokenReadOnlyTestDB(t)
	token := seedReadOnlyToken(t, db, common.TokenStatusEnabled, -1, 0, false)

	recorder := performReadOnlyTokenRequest(true, token.Key)

	require.Equal(t, http.StatusOK, recorder.Code)
	var reloaded model.Token
	require.NoError(t, db.First(&reloaded, token.Id).Error)
	require.Equal(t, common.TokenStatusExhausted, reloaded.Status)
}
