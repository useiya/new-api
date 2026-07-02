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
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func setupConcurrentLimitTest(t *testing.T, user *model.User) {
	t.Helper()

	gin.SetMode(gin.TestMode)

	oldRedisEnabled := common.RedisEnabled
	oldRDB := common.RDB
	oldUserMaxConcurrentRequests := common.UserMaxConcurrentRequests
	oldRelayGlobalConcurrentRequests := common.RelayGlobalConcurrentRequests
	oldDB := model.DB

	common.RedisEnabled = false
	common.RDB = nil
	common.RelayGlobalConcurrentRequests = 0
	common.ResetLocalRelayCurrentConcurrentForTest()
	localConcurrentCounters.Lock()
	localConcurrentCounters.values = make(map[string]*localConcurrentCounter)
	localConcurrentCounters.Unlock()

	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", strings.ReplaceAll(t.Name(), "/", "_"))
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite db: %v", err)
	}
	model.DB = db
	if err := db.AutoMigrate(&model.User{}); err != nil {
		t.Fatalf("migrate users: %v", err)
	}
	if err := db.Create(user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}

	t.Cleanup(func() {
		common.RedisEnabled = oldRedisEnabled
		common.RDB = oldRDB
		common.UserMaxConcurrentRequests = oldUserMaxConcurrentRequests
		common.RelayGlobalConcurrentRequests = oldRelayGlobalConcurrentRequests
		common.ResetLocalRelayCurrentConcurrentForTest()
		model.DB = oldDB
		localConcurrentCounters.Lock()
		localConcurrentCounters.values = make(map[string]*localConcurrentCounter)
		localConcurrentCounters.Unlock()
		sqlDB, err := db.DB()
		if err == nil {
			_ = sqlDB.Close()
		}
	})
}

func newConcurrentLimitRouter(userId int, entered chan<- struct{}, release <-chan struct{}) *gin.Engine {
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("id", userId)
		c.Next()
	})
	router.Use(UserConcurrentLimit())
	router.GET("/relay", func(c *gin.Context) {
		if entered != nil {
			entered <- struct{}{}
		}
		if release != nil {
			<-release
		}
		c.Status(http.StatusNoContent)
	})
	return router
}

func newRelayGlobalConcurrentLimitRouter(entered chan<- struct{}, release <-chan struct{}) *gin.Engine {
	router := gin.New()
	router.Use(RelayGlobalConcurrentLimit())
	router.GET("/relay", func(c *gin.Context) {
		if entered != nil {
			entered <- struct{}{}
		}
		if release != nil {
			<-release
		}
		c.Status(http.StatusNoContent)
	})
	return router
}

func TestAcquireChannelConcurrentSlotLimitsAndReleases(t *testing.T) {
	setupConcurrentLimitTest(t, &model.User{
		Id:          5,
		Username:    "channel-limit-user",
		Password:    "password123",
		DisplayName: "channel-limit-user",
		Role:        common.RoleCommonUser,
		Status:      common.UserStatusEnabled,
	})

	limit := 1
	channel := &model.Channel{Id: 1001, Name: "limited-channel", MaxConcurrentRequests: &limit}

	current, actualLimit, release, err := AcquireChannelConcurrentSlot(channel)
	if err != nil {
		t.Fatalf("acquire channel slot: %v", err)
	}
	if current != 1 || actualLimit != 1 || release == nil {
		t.Fatalf("unexpected first acquire: current=%d limit=%d release_nil=%t", current, actualLimit, release == nil)
	}

	current, actualLimit, rejectedRelease, err := AcquireChannelConcurrentSlot(channel)
	if err != nil {
		t.Fatalf("acquire saturated channel slot: %v", err)
	}
	if rejectedRelease != nil {
		t.Fatalf("expected saturated channel acquire to be rejected")
	}
	if current != 2 || actualLimit != 1 {
		t.Fatalf("unexpected saturated acquire status: current=%d limit=%d", current, actualLimit)
	}

	if err := release(); err != nil {
		t.Fatalf("release channel slot: %v", err)
	}

	if current := getLocalConcurrentCurrent("concurrent:channel:1001"); current != 0 {
		t.Fatalf("expected channel counter to be released, got %d", current)
	}
}

func TestAcquireChannelConcurrentSlotSkipsUnlimited(t *testing.T) {
	setupConcurrentLimitTest(t, &model.User{
		Id:          6,
		Username:    "channel-unlimited-user",
		Password:    "password123",
		DisplayName: "channel-unlimited-user",
		Role:        common.RoleCommonUser,
		Status:      common.UserStatusEnabled,
	})

	channel := &model.Channel{Id: 1002, Name: "unlimited-channel"}
	current, actualLimit, release, err := AcquireChannelConcurrentSlot(channel)
	if err != nil {
		t.Fatalf("acquire unlimited channel slot: %v", err)
	}
	if current != 0 || actualLimit != 0 || release != nil {
		t.Fatalf("expected unlimited channel to skip slot allocation, current=%d limit=%d release_nil=%t", current, actualLimit, release == nil)
	}
}

func TestUserConcurrentLimitUsesSystemDefaultWithoutUserOverride(t *testing.T) {
	setupConcurrentLimitTest(t, &model.User{
		Id:          1,
		Username:    "system-default-user",
		Password:    "password123",
		DisplayName: "system-default-user",
		Role:        common.RoleCommonUser,
		Status:      common.UserStatusEnabled,
	})
	common.UserMaxConcurrentRequests = 1

	entered := make(chan struct{}, 1)
	release := make(chan struct{})
	router := newConcurrentLimitRouter(1, entered, release)

	firstRecorder := httptest.NewRecorder()
	firstDone := make(chan struct{})
	go func() {
		router.ServeHTTP(firstRecorder, httptest.NewRequest(http.MethodGet, "/relay", nil))
		close(firstDone)
	}()
	<-entered

	current, userLimit, effectiveLimit, err := GetConcurrentStatus(1)
	if err != nil {
		t.Fatalf("get concurrent status: %v", err)
	}
	if current != 1 || userLimit != 0 || effectiveLimit != 1 {
		t.Fatalf("unexpected status while request is active: current=%d userLimit=%d effectiveLimit=%d", current, userLimit, effectiveLimit)
	}

	secondRecorder := httptest.NewRecorder()
	router.ServeHTTP(secondRecorder, httptest.NewRequest(http.MethodGet, "/relay", nil))
	if secondRecorder.Code != http.StatusTooManyRequests {
		t.Fatalf("expected second request to be limited, got status %d", secondRecorder.Code)
	}

	close(release)
	<-firstDone
	if firstRecorder.Code != http.StatusNoContent {
		t.Fatalf("expected first request to finish successfully, got status %d", firstRecorder.Code)
	}

	current, _, _, err = GetConcurrentStatus(1)
	if err != nil {
		t.Fatalf("get concurrent status after release: %v", err)
	}
	if current != 0 {
		t.Fatalf("expected counter to be released, got %d", current)
	}
}

func TestUserConcurrentLimitUserOverrideTakesPrecedence(t *testing.T) {
	userLimit := 2
	setupConcurrentLimitTest(t, &model.User{
		Id:                    2,
		Username:              "custom-limit-user",
		Password:              "password123",
		DisplayName:           "custom-limit-user",
		Role:                  common.RoleCommonUser,
		Status:                common.UserStatusEnabled,
		MaxConcurrentRequests: &userLimit,
	})
	common.UserMaxConcurrentRequests = 1

	entered := make(chan struct{}, 2)
	release := make(chan struct{})
	router := newConcurrentLimitRouter(2, entered, release)

	firstRecorder := httptest.NewRecorder()
	secondRecorder := httptest.NewRecorder()
	firstDone := make(chan struct{})
	secondDone := make(chan struct{})
	go func() {
		router.ServeHTTP(firstRecorder, httptest.NewRequest(http.MethodGet, "/relay", nil))
		close(firstDone)
	}()
	go func() {
		router.ServeHTTP(secondRecorder, httptest.NewRequest(http.MethodGet, "/relay", nil))
		close(secondDone)
	}()
	<-entered
	<-entered

	current, userLimitStatus, effectiveLimit, err := GetConcurrentStatus(2)
	if err != nil {
		t.Fatalf("get concurrent status: %v", err)
	}
	if current != 2 || userLimitStatus != 2 || effectiveLimit != 2 {
		t.Fatalf("unexpected status while requests are active: current=%d userLimit=%d effectiveLimit=%d", current, userLimitStatus, effectiveLimit)
	}

	thirdRecorder := httptest.NewRecorder()
	router.ServeHTTP(thirdRecorder, httptest.NewRequest(http.MethodGet, "/relay", nil))
	if thirdRecorder.Code != http.StatusTooManyRequests {
		t.Fatalf("expected third request to be limited by user override, got status %d", thirdRecorder.Code)
	}

	close(release)
	<-firstDone
	<-secondDone
	if firstRecorder.Code != http.StatusNoContent || secondRecorder.Code != http.StatusNoContent {
		t.Fatalf("expected active requests to finish successfully, got %d and %d", firstRecorder.Code, secondRecorder.Code)
	}
}

func TestRelayGlobalConcurrentLimit(t *testing.T) {
	setupConcurrentLimitTest(t, &model.User{
		Id:          3,
		Username:    "global-limit-user",
		Password:    "password123",
		DisplayName: "global-limit-user",
		Role:        common.RoleCommonUser,
		Status:      common.UserStatusEnabled,
	})
	common.RelayGlobalConcurrentRequests = 1

	entered := make(chan struct{}, 1)
	release := make(chan struct{})
	router := newRelayGlobalConcurrentLimitRouter(entered, release)

	firstRecorder := httptest.NewRecorder()
	firstDone := make(chan struct{})
	go func() {
		router.ServeHTTP(firstRecorder, httptest.NewRequest(http.MethodGet, "/relay", nil))
		close(firstDone)
	}()
	<-entered

	secondRecorder := httptest.NewRecorder()
	router.ServeHTTP(secondRecorder, httptest.NewRequest(http.MethodGet, "/relay", nil))
	if secondRecorder.Code != http.StatusTooManyRequests {
		t.Fatalf("expected second request to be limited by global relay cap, got status %d", secondRecorder.Code)
	}

	close(release)
	<-firstDone
	if firstRecorder.Code != http.StatusNoContent {
		t.Fatalf("expected first request to finish successfully, got status %d", firstRecorder.Code)
	}

	if current := getLocalConcurrentCurrent(common.RelayGlobalConcurrentKey); current != 0 {
		t.Fatalf("expected global relay counter to be released, got %d", current)
	}
}

func TestRelayGlobalConcurrentLimitTracksCurrentWhenUnlimited(t *testing.T) {
	setupConcurrentLimitTest(t, &model.User{
		Id:          4,
		Username:    "global-unlimited-user",
		Password:    "password123",
		DisplayName: "global-unlimited-user",
		Role:        common.RoleCommonUser,
		Status:      common.UserStatusEnabled,
	})
	common.RelayGlobalConcurrentRequests = 0

	entered := make(chan struct{}, 1)
	release := make(chan struct{})
	router := newRelayGlobalConcurrentLimitRouter(entered, release)

	recorder := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/relay", nil))
		close(done)
	}()
	<-entered

	if current := common.GetLocalRelayCurrentConcurrent(); current != 1 {
		t.Fatalf("expected local relay current concurrent to be tracked, got %d", current)
	}
	if current := getLocalConcurrentCurrent(common.RelayGlobalConcurrentKey); current != 1 {
		t.Fatalf("expected global relay counter to be tracked, got %d", current)
	}

	close(release)
	<-done
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("expected request to finish successfully, got status %d", recorder.Code)
	}

	if current := common.GetLocalRelayCurrentConcurrent(); current != 0 {
		t.Fatalf("expected local relay current concurrent to be released, got %d", current)
	}
	if current := getLocalConcurrentCurrent(common.RelayGlobalConcurrentKey); current != 0 {
		t.Fatalf("expected global relay counter to be released, got %d", current)
	}
}
