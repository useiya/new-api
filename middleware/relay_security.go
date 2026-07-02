package middleware

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/gin-gonic/gin"
)

type countingReadCloser struct {
	io.ReadCloser
	read     int64
	maxRead  int64
	exceeded bool
}

func (r *countingReadCloser) Read(p []byte) (int, error) {
	if r.maxRead > 0 {
		remaining := r.maxRead - r.read
		if remaining <= 0 {
			r.exceeded = true
			return 0, common.ErrRequestBodyTooLarge
		}
		if int64(len(p)) > remaining+1 {
			p = p[:remaining+1]
		}
	}
	n, err := r.ReadCloser.Read(p)
	r.read += int64(n)
	if r.maxRead > 0 && r.read > r.maxRead {
		r.exceeded = true
		return n, common.ErrRequestBodyTooLarge
	}
	return n, err
}

// RelayRequestBodyLimit applies route-class specific post-decompression body
// limits. It must run after DecompressRequestMiddleware so compressed payloads
// are constrained by expanded size, not wire size.
func RelayRequestBodyLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !common.RelayRequestBodyLimitEnabled || c.Request == nil || c.Request.Body == nil || c.Request.Method == http.MethodGet {
			c.Next()
			return
		}

		class := classifyRelayRoute(c.Request.URL.Path)
		maxMB := relayBodyLimitMB(class)
		if maxMB <= 0 {
			c.Next()
			return
		}

		maxBytes := int64(maxMB) << 20
		if common.RelayAttackModeEnabled {
			maxBytes = tightenPositiveBytes(maxBytes, common.AttackModeBodyLimitPercent)
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		c.Next()
		if c.Writer.Status() == http.StatusRequestEntityTooLarge || c.IsAborted() && c.Writer.Status() == http.StatusRequestEntityTooLarge {
			RecordSecurityReject("relay", "body_"+class)
		}
	}
}

func relayBodyLimitMB(class string) int {
	switch class {
	case relayClassModels:
		return common.RelayModelsBodyLimitMB
	case relayClassEmbedding:
		return common.RelayEmbeddingBodyLimitMB
	case relayClassImage:
		return common.RelayImageBodyLimitMB
	case relayClassAudio:
		return common.RelayAudioBodyLimitMB
	case relayClassRealtime:
		return common.RelayRealtimeBodyLimitMB
	case relayClassTask:
		return common.RelayTaskBodyLimitMB
	default:
		return common.RelayTextBodyLimitMB
	}
}

// CompressedRequestGuard observes compressed relay request bodies and rejects
// suspicious expansion ratios after downstream handlers read the body. The
// expanded size is already bounded by MaxBytesReader; this guard adds a signal
// against tiny compressed bombs that expand close to the configured cap.
func CompressedRequestGuard() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !common.CompressedRequestGuardEnabled || c.Request == nil || c.Request.Body == nil || c.Request.Method == http.MethodGet {
			c.Next()
			return
		}

		encoding := strings.TrimSpace(c.GetHeader("X-Original-Content-Encoding"))
		if encoding == "" {
			encoding = strings.TrimSpace(c.GetHeader("Content-Encoding"))
		}
		if encoding == "" || strings.EqualFold(encoding, "identity") {
			c.Next()
			return
		}

		compressedBytes := c.GetHeader("X-Original-Content-Length")
		if compressedBytes == "" {
			compressedBytes = c.GetHeader("Content-Length")
		}
		wireSize, _ := strconv.ParseInt(strings.TrimSpace(compressedBytes), 10, 64)
		if wireSize <= 0 {
			wireSize = c.Request.ContentLength
		}

		maxRatio := common.CompressedRequestMaxRatio
		if common.RelayAttackModeEnabled && common.AttackModeCompressedMaxRatio > 0 {
			maxRatio = common.AttackModeCompressedMaxRatio
		}
		var maxExpandedByRatio int64
		if wireSize > 0 && maxRatio > 0 {
			maxExpandedByRatio = wireSize * int64(maxRatio)
		}

		counter := &countingReadCloser{ReadCloser: c.Request.Body, maxRead: maxExpandedByRatio}
		c.Request.Body = counter
		c.Next()

		if counter.exceeded {
			common.SysError(fmt.Sprintf("compressed request expansion ratio exceeded: path=%s encoding=%s compressed=%d expanded=%d max_ratio=%d", c.Request.URL.Path, encoding, wireSize, counter.read, maxRatio))
			RecordSecurityReject("relay", "compressed_ratio")
		}
	}
}

// AttackModeGuard is an operator-controlled emergency posture. It should stay
// cheap: method/header gating only, no body parsing or DB work.
func AttackModeGuard() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !common.RelayAttackModeEnabled || c.Request == nil {
			c.Next()
			return
		}
		class := classifyRelayRoute(c.Request.URL.Path)
		if common.AttackModeDisableModels && class == relayClassModels {
			abortRelaySecurity(c, http.StatusTooManyRequests, "Relay attack mode is enabled; model listing is temporarily limited.", "attack_mode_models")
			return
		}
		if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodPost {
			abortRelaySecurity(c, http.StatusMethodNotAllowed, "Relay attack mode allows only GET and POST requests.", "attack_mode_method")
			return
		}
		c.Next()
	}
}

// RelayDownstreamGuard is an operator-controlled relay kill switch. It rejects
// requests that would dispatch work to an upstream provider before distribution
// and billing can start.
func RelayDownstreamGuard() gin.HandlerFunc {
	return func(c *gin.Context) {
		if common.RelayDownstreamEnabled {
			c.Next()
			return
		}
		RecordSecurityReject("relay", "downstream_disabled")
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": gin.H{
				"message": "Relay downstream calls are temporarily disabled.",
				"type":    "service_unavailable",
				"code":    "downstream_disabled",
			},
		})
		c.Abort()
	}
}

// RelayActiveConnectionLimit limits active long-lived relay slots. It runs after
// auth so users also hit UserConcurrentLimit, but before upstream distribution.
func RelayActiveConnectionLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !common.RelayActiveConnectionLimitEnabled || c.Request == nil {
			c.Next()
			return
		}

		class := classifyRelayRoute(c.Request.URL.Path)
		if class != relayClassRealtime && !isStreamingLikeRequest(c) {
			c.Next()
			return
		}

		limit := common.RelayRealtimeActiveConnLimit
		keyClass := relayClassRealtime
		if class != relayClassRealtime {
			limit = common.RelayStreamActiveConnLimit
			keyClass = "stream"
		}
		if common.RelayAttackModeEnabled {
			limit = tightenPositiveLimit(limit, common.AttackModeActiveConnLimitPercent)
		}
		if limit <= 0 {
			c.Next()
			return
		}

		userID := c.GetInt("id")
		key := fmt.Sprintf("concurrent:relay:%s:user:%d", keyClass, userID)
		if userID == 0 {
			key = fmt.Sprintf("concurrent:relay:%s:ip:%s", keyClass, GetClientIP(c))
		}

		current, release, err := acquireConcurrentSlot(context.Background(), key, limit)
		if err != nil {
			common.SysError(fmt.Sprintf("failed to acquire relay active connection slot for %s: %s", key, err.Error()))
			c.Next()
			return
		}
		if release == nil {
			abortRelaySecurity(c, http.StatusTooManyRequests, fmt.Sprintf("Relay active connection limit exceeded. Maximum %d active connections allowed.", limit), "active_connection")
			_ = current
			return
		}
		defer func() {
			if err := release(); err != nil {
				common.SysError(fmt.Sprintf("failed to release relay active connection slot for %s: %s", key, err.Error()))
			}
		}()

		c.Next()
	}
}

func isStreamingLikeRequest(c *gin.Context) bool {
	if c == nil || c.Request == nil {
		return false
	}
	if strings.EqualFold(c.GetHeader("Upgrade"), "websocket") {
		return true
	}
	if strings.Contains(strings.ToLower(c.GetHeader("Accept")), "text/event-stream") {
		return true
	}
	if strings.EqualFold(c.Query("stream"), "true") {
		return true
	}
	return false
}

func tightenPositiveLimit(value int, percent int) int {
	if value <= 0 || percent <= 0 || percent >= 100 {
		return value
	}
	newValue := value * percent / 100
	if newValue < 1 {
		return 1
	}
	return newValue
}

func tightenPositiveBytes(value int64, percent int) int64 {
	if value <= 0 || percent <= 0 || percent >= 100 {
		return value
	}
	newValue := value * int64(percent) / 100
	if newValue < 1 {
		return 1
	}
	return newValue
}

func abortRelaySecurity(c *gin.Context, statusCode int, message string, reason string) {
	RecordSecurityReject("relay", reason)
	c.JSON(statusCode, gin.H{
		"error": gin.H{
			"message": message,
			"type":    "rate_limit_exceeded",
			"code":    "rate_limit_exceeded",
		},
	})
	c.Abort()
}

// responseBodyWriter lets net/http detect optional streaming interfaces after
// wrapping a Gin response writer. This keeps websocket/SSE paths compatible.
type responseBodyWriter struct {
	gin.ResponseWriter
}

func (w *responseBodyWriter) Flush() {
	if flusher, ok := w.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

func (w *responseBodyWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	hijacker, ok := w.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, http.ErrNotSupported
	}
	return hijacker.Hijack()
}

func (w *responseBodyWriter) CloseNotify() <-chan bool {
	if notifier, ok := w.ResponseWriter.(http.CloseNotifier); ok {
		return notifier.CloseNotify()
	}
	ch := make(chan bool)
	return ch
}

func (w *responseBodyWriter) Push(target string, opts *http.PushOptions) error {
	pusher, ok := w.ResponseWriter.(http.Pusher)
	if !ok {
		return http.ErrNotSupported
	}
	return pusher.Push(target, opts)
}

var _ http.Flusher = (*responseBodyWriter)(nil)
var _ http.Hijacker = (*responseBodyWriter)(nil)
var _ http.CloseNotifier = (*responseBodyWriter)(nil)
var _ http.Pusher = (*responseBodyWriter)(nil)

// RelayResponseBodyLimit enforces response byte caps for endpoints where the
// server itself creates relay responses. Streaming and websocket responses are
// intentionally skipped to avoid cutting long-lived protocol frames.
func RelayResponseBodyLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !common.RelayAttackModeEnabled || common.AttackModeResponseBodyLimitMB <= 0 || c.Request == nil || isStreamingLikeRequest(c) || classifyRelayRoute(c.Request.URL.Path) == relayClassRealtime {
			c.Next()
			return
		}
		maxBytes := int64(common.AttackModeResponseBodyLimitMB) << 20
		writer := &limitedResponseWriter{responseBodyWriter: responseBodyWriter{ResponseWriter: c.Writer}, maxBytes: maxBytes}
		c.Writer = writer
		c.Next()
		if writer.limited {
			RecordSecurityReject("relay", "response_body")
		}
	}
}

type limitedResponseWriter struct {
	responseBodyWriter
	maxBytes int64
	written  int64
	limited  bool
}

func (w *limitedResponseWriter) Write(data []byte) (int, error) {
	if w.maxBytes <= 0 || w.limited {
		return 0, nil
	}
	remaining := w.maxBytes - w.written
	if remaining <= 0 {
		w.limited = true
		return 0, nil
	}
	if int64(len(data)) > remaining {
		data = data[:remaining]
		w.limited = true
	}
	n, err := w.ResponseWriter.Write(data)
	w.written += int64(n)
	return n, err
}

func (w *limitedResponseWriter) WriteString(s string) (int, error) {
	return w.Write([]byte(s))
}
