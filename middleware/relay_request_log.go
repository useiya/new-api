package middleware

import (
	"fmt"
	"net/http"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
)

// RelayRequestLogFallback records authenticated relay requests that were
// rejected before normal relay billing/error handling could persist a request
// log. Successful billable requests are logged by RecordConsumeLog; upstream
// errors are logged by controller.processChannelError.
func RelayRequestLogFallback() gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()
		if common.GetContextKeyTime(c, constant.ContextKeyRequestStartTime).IsZero() {
			common.SetContextKey(c, constant.ContextKeyRequestStartTime, startTime)
		}

		c.Next()

		if !constant.ErrorLogEnabled || common.GetContextKeyBool(c, constant.ContextKeyRelayRequestLogged) {
			return
		}

		statusCode := c.Writer.Status()
		if statusCode < http.StatusBadRequest {
			return
		}

		userId := c.GetInt("id")
		if userId <= 0 {
			return
		}

		requestPath := ""
		requestMethod := ""
		if c.Request != nil && c.Request.URL != nil {
			requestPath = c.Request.URL.Path
			requestMethod = c.Request.Method
		}

		statusText := http.StatusText(statusCode)
		if statusText == "" {
			statusText = "request failed"
		}
		content := fmt.Sprintf("relay request rejected before consumption: status %d %s", statusCode, statusText)
		if rejectReason := common.GetContextKeyString(c, constant.ContextKeyRelayRequestRejectReason); rejectReason != "" {
			content = fmt.Sprintf("relay request rejected before consumption: %s", rejectReason)
		}

		other := map[string]interface{}{
			"request_path":   requestPath,
			"request_method": requestMethod,
			"route_class":    classifyRelayRoute(requestPath),
			"error_type":     "relay_request_rejected",
			"error_code":     fmt.Sprintf("http_%d", statusCode),
			"status_code":    statusCode,
		}

		start := common.GetContextKeyTime(c, constant.ContextKeyRequestStartTime)
		if start.IsZero() {
			start = startTime
		}

		model.RecordErrorLog(
			c,
			userId,
			c.GetInt("channel_id"),
			c.GetString("original_model"),
			c.GetString("token_name"),
			content,
			c.GetInt("token_id"),
			int(time.Since(start).Seconds()),
			common.GetContextKeyBool(c, constant.ContextKeyIsStream),
			c.GetString("group"),
			other,
		)
	}
}
