package middleware

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/types"
	"github.com/gin-gonic/gin"
)

const (
	// 并发计数器过期时间（防止泄漏）
	ConcurrentCounterExpiration = 5 * time.Minute
)

const releaseConcurrentSlotScript = `
local current = redis.call("GET", KEYS[1])
if not current then
	return 0
end
current = tonumber(current)
if current <= 1 then
	redis.call("DEL", KEYS[1])
	return 0
end
return redis.call("DECR", KEYS[1])
`

type localConcurrentCounter struct {
	current   int
	expiresAt time.Time
}

var localConcurrentCounters = struct {
	sync.Mutex
	values map[string]*localConcurrentCounter
}{
	values: make(map[string]*localConcurrentCounter),
}

// UserConcurrentLimit 用户级并发限制中间件
// 优先使用用户单独配置，否则使用系统默认配置；0 表示不限制。
func UserConcurrentLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 获取用户 ID
		userId := c.GetInt("id")

		if userId == 0 {
			c.Next()
			return
		}

		// 获取实际生效的用户级并发限制
		actualLimit, userLimit := getConcurrentLimits(userId)

		// 如果没有配置任何限制，直接通过
		if actualLimit <= 0 {
			c.Next()
			return
		}

		ctx := context.Background()

		redisKey := fmt.Sprintf("concurrent:user:%d", userId)

		current, release, err := acquireConcurrentSlot(ctx, redisKey, actualLimit)
		if err != nil {
			common.SysError(fmt.Sprintf("failed to acquire concurrent slot for user %d: %s", userId, err.Error()))
			c.Next()
			return
		}

		// 检查是否超过限制
		if release == nil {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": map[string]interface{}{
					"message": fmt.Sprintf("Concurrent request limit exceeded. Maximum %d concurrent requests allowed.", actualLimit),
					"type":    "concurrent_limit_exceeded",
					"code":    "rate_limit_exceeded",
					"param":   nil,
					"details": map[string]interface{}{
						"current_concurrent": current - 1,
						"max_concurrent":     actualLimit,
						"limit_type":         "user",
						"user_limit":         userLimit,
						"system_limit":       common.UserMaxConcurrentRequests,
					},
				},
			})
			c.Abort()
			return
		}

		// 请求完成后递减（使用 defer 确保一定会执行）
		defer func() {
			if decrementErr := release(); decrementErr != nil {
				common.SysError(fmt.Sprintf("failed to decrement concurrent count for user %d: %s", userId, decrementErr.Error()))
			}
		}()

		c.Next()
	}
}

// RelayGlobalConcurrentLimit limits total concurrent relay requests across all
// authenticated users on this deployment. 0 means unlimited.
func RelayGlobalConcurrentLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		limit := common.RelayGlobalConcurrentRequests

		current, release, err := acquireRelayGlobalConcurrentSlot(context.Background(), limit)
		if err != nil {
			common.SysError(fmt.Sprintf("failed to acquire global relay concurrent slot: %s", err.Error()))
			c.Next()
			return
		}
		if release == nil {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": map[string]interface{}{
					"message": fmt.Sprintf("Global relay concurrent request limit exceeded. Maximum %d concurrent requests allowed.", limit),
					"type":    "concurrent_limit_exceeded",
					"code":    "rate_limit_exceeded",
					"param":   nil,
					"details": map[string]interface{}{
						"current_concurrent": current - 1,
						"max_concurrent":     limit,
						"limit_type":         "global_relay",
					},
				},
			})
			c.Abort()
			return
		}

		common.AddLocalRelayCurrentConcurrent(1)
		defer func() {
			common.AddLocalRelayCurrentConcurrent(-1)
			if decrementErr := release(); decrementErr != nil {
				common.SysError(fmt.Sprintf("failed to decrement global relay concurrent count: %s", decrementErr.Error()))
			}
		}()

		c.Next()
	}
}

// AcquireChannelConcurrentSlot acquires one runtime slot for a selected channel.
// A nil release function means the channel's configured limit has been reached.
// nil/<=0 channel limits are treated as unlimited and do not allocate a slot.
func AcquireChannelConcurrentSlot(channel *model.Channel) (current int64, limit int, release func() error, err error) {
	if channel == nil || channel.MaxConcurrentRequests == nil || *channel.MaxConcurrentRequests <= 0 {
		return 0, 0, nil, nil
	}
	limit = *channel.MaxConcurrentRequests
	key := fmt.Sprintf("concurrent:channel:%d", channel.Id)
	current, release, err = acquireConcurrentSlot(context.Background(), key, limit)
	return current, limit, release, err
}

// ChannelConcurrentLimitError converts a saturated channel slot into a relay error.
// The error intentionally uses 429 so existing retry rules can try another channel
// when the request is not pinned to one specific channel.
func ChannelConcurrentLimitError(channel *model.Channel, current int64, limit int) *types.NewAPIError {
	channelID := 0
	channelName := ""
	if channel != nil {
		channelID = channel.Id
		channelName = channel.Name
	}
	return types.NewErrorWithStatusCode(
		fmt.Errorf("Channel concurrent request limit exceeded. Maximum %d concurrent requests allowed for channel #%d %s.", limit, channelID, channelName),
		types.ErrorCodeChannelConcurrentLimitExceeded,
		http.StatusTooManyRequests,
		types.ErrOptionWithNoRecordErrorLog(),
	)
}

func acquireRelayGlobalConcurrentSlot(ctx context.Context, limit int) (int64, func() error, error) {
	if limit > 0 {
		return acquireConcurrentSlot(ctx, common.RelayGlobalConcurrentKey, limit)
	}
	return acquireUnboundedConcurrentSlot(ctx, common.RelayGlobalConcurrentKey)
}

func acquireUnboundedConcurrentSlot(ctx context.Context, key string) (int64, func() error, error) {
	if common.RedisAvailable() {
		current, err := common.RDB.Incr(ctx, key).Result()
		if err != nil {
			common.SysError(fmt.Sprintf("failed to increment Redis concurrent count for %s: %s; falling back to local counter", key, err.Error()))
			return acquireLocalUnboundedConcurrentSlot(key)
		}
		common.RDB.Expire(ctx, key, ConcurrentCounterExpiration)
		return current, func() error {
			return releaseRedisConcurrentSlot(ctx, key)
		}, nil
	}
	return acquireLocalUnboundedConcurrentSlot(key)
}

func acquireConcurrentSlot(ctx context.Context, key string, limit int) (int64, func() error, error) {
	if common.RedisAvailable() {
		current, err := common.RDB.Incr(ctx, key).Result()
		if err != nil {
			common.SysError(fmt.Sprintf("failed to increment Redis concurrent count for %s: %s; falling back to local limiter", key, err.Error()))
			return acquireLocalConcurrentSlot(key, limit)
		}
		common.RDB.Expire(ctx, key, ConcurrentCounterExpiration)
		if current > int64(limit) {
			if decrementErr := releaseRedisConcurrentSlot(ctx, key); decrementErr != nil {
				common.SysError(fmt.Sprintf("failed to release rejected Redis concurrent slot for %s: %s", key, decrementErr.Error()))
			}
			return current, nil, nil
		}
		return current, func() error {
			return releaseRedisConcurrentSlot(ctx, key)
		}, nil
	}
	return acquireLocalConcurrentSlot(key, limit)
}

func acquireLocalUnboundedConcurrentSlot(key string) (int64, func() error, error) {
	localConcurrentCounters.Lock()
	defer localConcurrentCounters.Unlock()

	now := time.Now()
	counter := localConcurrentCounters.values[key]
	if counter == nil || now.After(counter.expiresAt) {
		counter = &localConcurrentCounter{}
		localConcurrentCounters.values[key] = counter
	}

	counter.current++
	counter.expiresAt = now.Add(ConcurrentCounterExpiration)
	current := counter.current

	return int64(current), func() error {
		localConcurrentCounters.Lock()
		defer localConcurrentCounters.Unlock()
		if latest := localConcurrentCounters.values[key]; latest != nil {
			latest.current--
			if latest.current <= 0 {
				delete(localConcurrentCounters.values, key)
			} else {
				latest.expiresAt = time.Now().Add(ConcurrentCounterExpiration)
			}
		}
		return nil
	}, nil
}

func releaseRedisConcurrentSlot(ctx context.Context, key string) error {
	return common.RDB.Eval(ctx, releaseConcurrentSlotScript, []string{key}).Err()
}

func acquireLocalConcurrentSlot(key string, limit int) (int64, func() error, error) {
	localConcurrentCounters.Lock()
	defer localConcurrentCounters.Unlock()

	now := time.Now()
	counter := localConcurrentCounters.values[key]
	if counter == nil || now.After(counter.expiresAt) {
		counter = &localConcurrentCounter{}
		localConcurrentCounters.values[key] = counter
	}

	counter.current++
	counter.expiresAt = now.Add(ConcurrentCounterExpiration)
	current := counter.current
	if current > limit {
		counter.current--
		if counter.current <= 0 {
			delete(localConcurrentCounters.values, key)
		}
		return int64(current), nil, nil
	}

	return int64(current), func() error {
		localConcurrentCounters.Lock()
		defer localConcurrentCounters.Unlock()
		if latest := localConcurrentCounters.values[key]; latest != nil {
			latest.current--
			if latest.current <= 0 {
				delete(localConcurrentCounters.values, key)
			} else {
				latest.expiresAt = time.Now().Add(ConcurrentCounterExpiration)
			}
		}
		return nil
	}, nil
}

func getLocalConcurrentCurrent(key string) int {
	localConcurrentCounters.Lock()
	defer localConcurrentCounters.Unlock()

	counter := localConcurrentCounters.values[key]
	if counter == nil || time.Now().After(counter.expiresAt) {
		delete(localConcurrentCounters.values, key)
		return 0
	}
	return counter.current
}

// getConcurrentLimits 获取实际生效的用户级并发限制。
// 返回：(effectiveLimit, userCustomLimit)，0 表示不限制。
func getConcurrentLimits(userId int) (int, int) {
	userLimit := 0
	user, err := model.GetUserById(userId, false)
	if err == nil && user != nil && user.MaxConcurrentRequests != nil && *user.MaxConcurrentRequests > 0 {
		userLimit = *user.MaxConcurrentRequests
	}
	if userLimit > 0 {
		return userLimit, userLimit
	}
	if common.UserMaxConcurrentRequests > 0 {
		return common.UserMaxConcurrentRequests, 0
	}
	return 0, 0
}

// GetConcurrentStatus 获取并发状态（用于监控）
func GetConcurrentStatus(userId int) (userCurrent, userLimit, effectiveLimit int, err error) {
	ctx := context.Background()

	effectiveLimit, userLimitCfg := getConcurrentLimits(userId)

	// 获取当前并发数
	userKey := fmt.Sprintf("concurrent:user:%d", userId)

	userCurrentVal := 0
	if common.RedisAvailable() {
		userCurrentVal, _ = common.RDB.Get(ctx, userKey).Int()
	} else {
		userCurrentVal = getLocalConcurrentCurrent(userKey)
	}

	return userCurrentVal, userLimitCfg, effectiveLimit, nil
}

// GetTokenConcurrentStatus 获取 Token 当前并发状态（用于监控，保持向后兼容）
func GetTokenConcurrentStatus(tokenId int) (current int, limit int, err error) {
	if !common.RedisAvailable() {
		return 0, 0, fmt.Errorf("Redis not available")
	}

	token, err := model.GetTokenById(tokenId)
	if err != nil || token == nil {
		return 0, 0, fmt.Errorf("token not found")
	}

	if token.MaxConcurrentRequests == nil {
		return 0, 0, nil // 未配置限制
	}

	ctx := context.Background()
	redisKey := fmt.Sprintf("concurrent:token:%d", tokenId)

	currentCount, err := common.RDB.Get(ctx, redisKey).Int()
	if err != nil && err.Error() != "redis: nil" {
		return 0, *token.MaxConcurrentRequests, err
	}

	if err != nil { // redis: nil
		currentCount = 0
	}

	return currentCount, *token.MaxConcurrentRequests, nil
}
