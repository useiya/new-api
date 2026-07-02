package router

import (
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/controller"
	"github.com/QuantumNous/new-api/middleware"
	"github.com/QuantumNous/new-api/relay"
	"github.com/QuantumNous/new-api/types"

	"github.com/gin-gonic/gin"
)

func SetRelayRouter(router *gin.Engine) {
	router.Use(middleware.CORS())
	router.Use(middleware.DecompressRequestMiddleware())
	router.Use(middleware.CompressedRequestGuard())
	router.Use(middleware.BodyStorageCleanup()) // 清理请求体存储
	router.Use(middleware.StatsMiddleware())
	// https://platform.openai.com/docs/api-reference/introduction
	modelsRouter := router.Group("/v1/models")
	modelsRouter.Use(middleware.RouteTag("relay"))
	modelsRouter.Use(middleware.AttackModeGuard())
	modelsRouter.Use(middleware.RelayRequestBodyLimit())
	modelsRouter.Use(middleware.RelayResponseBodyLimit())
	modelsRouter.Use(middleware.GlobalRelayRateLimit())
	modelsRouter.Use(middleware.RelayRouteClassRateLimit())
	modelsRouter.Use(middleware.TokenAuth())
	{
		modelsRouter.GET("", func(c *gin.Context) {
			switch {
			case c.GetHeader("x-api-key") != "" && c.GetHeader("anthropic-version") != "":
				controller.ListModels(c, constant.ChannelTypeAnthropic)
			case c.GetHeader("x-goog-api-key") != "" || c.Query("key") != "": // 单独的适配
				controller.RetrieveModel(c, constant.ChannelTypeGemini)
			default:
				controller.ListModels(c, constant.ChannelTypeOpenAI)
			}
		})

		modelsRouter.GET("/:model", func(c *gin.Context) {
			switch {
			case c.GetHeader("x-api-key") != "" && c.GetHeader("anthropic-version") != "":
				controller.RetrieveModel(c, constant.ChannelTypeAnthropic)
			default:
				controller.RetrieveModel(c, constant.ChannelTypeOpenAI)
			}
		})
	}

	geminiRouter := router.Group("/v1beta/models")
	geminiRouter.Use(middleware.RouteTag("relay"))
	geminiRouter.Use(middleware.AttackModeGuard())
	geminiRouter.Use(middleware.RelayRequestBodyLimit())
	geminiRouter.Use(middleware.RelayResponseBodyLimit())
	geminiRouter.Use(middleware.GlobalRelayRateLimit())
	geminiRouter.Use(middleware.RelayRouteClassRateLimit())
	geminiRouter.Use(middleware.TokenAuth())
	{
		geminiRouter.GET("", func(c *gin.Context) {
			controller.ListModels(c, constant.ChannelTypeGemini)
		})
	}

	geminiCompatibleRouter := router.Group("/v1beta/openai/models")
	geminiCompatibleRouter.Use(middleware.RouteTag("relay"))
	geminiCompatibleRouter.Use(middleware.AttackModeGuard())
	geminiCompatibleRouter.Use(middleware.RelayRequestBodyLimit())
	geminiCompatibleRouter.Use(middleware.RelayResponseBodyLimit())
	geminiCompatibleRouter.Use(middleware.GlobalRelayRateLimit())
	geminiCompatibleRouter.Use(middleware.RelayRouteClassRateLimit())
	geminiCompatibleRouter.Use(middleware.TokenAuth())
	{
		geminiCompatibleRouter.GET("", func(c *gin.Context) {
			controller.ListModels(c, constant.ChannelTypeOpenAI)
		})
	}

	playgroundRouter := router.Group("/pg")
	playgroundRouter.Use(middleware.RouteTag("relay"))
	playgroundRouter.Use(middleware.SystemPerformanceCheck())
	playgroundRouter.Use(middleware.UserAuth(), middleware.RelayDownstreamGuard(), middleware.UserConcurrentLimit(), middleware.RelayGlobalConcurrentLimit(), middleware.Distribute())
	{
		playgroundRouter.POST("/chat/completions", controller.Playground)
	}
	relayV1Router := router.Group("/v1")
	relayV1Router.Use(middleware.RouteTag("relay"))
	relayV1Router.Use(middleware.SystemPerformanceCheck())
	relayV1Router.Use(middleware.AttackModeGuard())
	relayV1Router.Use(middleware.RelayRequestBodyLimit())
	relayV1Router.Use(middleware.RelayResponseBodyLimit())
	relayV1Router.Use(middleware.GlobalRelayRateLimit())
	relayV1Router.Use(middleware.RelayRouteClassRateLimit())
	relayV1Router.Use(middleware.TokenAuth())
	relayV1Router.Use(middleware.UserConcurrentLimit()) // 用户并发控制
	relayV1Router.Use(middleware.RelayGlobalConcurrentLimit())
	relayV1Router.Use(middleware.ModelRequestRateLimit())
	relayV1Router.Use(middleware.RelayActiveConnectionLimit())
	{
		// WebSocket 路由（统一到 Relay）
		wsRouter := relayV1Router.Group("")
		wsRouter.Use(middleware.RelayDownstreamGuard())
		wsRouter.Use(middleware.Distribute())
		wsRouter.GET("/realtime", func(c *gin.Context) {
			controller.Relay(c, types.RelayFormatOpenAIRealtime)
		})
	}
	{
		//http router
		httpRouter := relayV1Router.Group("")
		httpRouter.Use(middleware.Distribute())

		// claude related routes
		httpRouter.POST("/messages", middleware.RelayDownstreamGuard(), func(c *gin.Context) {
			controller.Relay(c, types.RelayFormatClaude)
		})

		// chat related routes
		httpRouter.POST("/completions", middleware.RelayDownstreamGuard(), func(c *gin.Context) {
			controller.Relay(c, types.RelayFormatOpenAI)
		})
		httpRouter.POST("/chat/completions", middleware.RelayDownstreamGuard(), func(c *gin.Context) {
			controller.Relay(c, types.RelayFormatOpenAI)
		})

		// response related routes
		httpRouter.POST("/responses", middleware.RelayDownstreamGuard(), func(c *gin.Context) {
			controller.Relay(c, types.RelayFormatOpenAIResponses)
		})
		httpRouter.POST("/responses/compact", middleware.RelayDownstreamGuard(), func(c *gin.Context) {
			controller.Relay(c, types.RelayFormatOpenAIResponsesCompaction)
		})

		// image related routes
		httpRouter.POST("/edits", middleware.RelayDownstreamGuard(), func(c *gin.Context) {
			controller.Relay(c, types.RelayFormatOpenAIImage)
		})
		httpRouter.POST("/images/generations", middleware.RelayDownstreamGuard(), func(c *gin.Context) {
			controller.Relay(c, types.RelayFormatOpenAIImage)
		})
		httpRouter.POST("/images/edits", middleware.RelayDownstreamGuard(), func(c *gin.Context) {
			controller.Relay(c, types.RelayFormatOpenAIImage)
		})

		// embedding related routes
		httpRouter.POST("/embeddings", middleware.RelayDownstreamGuard(), func(c *gin.Context) {
			controller.Relay(c, types.RelayFormatEmbedding)
		})

		// audio related routes
		httpRouter.POST("/audio/transcriptions", middleware.RelayDownstreamGuard(), func(c *gin.Context) {
			controller.Relay(c, types.RelayFormatOpenAIAudio)
		})
		httpRouter.POST("/audio/translations", middleware.RelayDownstreamGuard(), func(c *gin.Context) {
			controller.Relay(c, types.RelayFormatOpenAIAudio)
		})
		httpRouter.POST("/audio/speech", middleware.RelayDownstreamGuard(), func(c *gin.Context) {
			controller.Relay(c, types.RelayFormatOpenAIAudio)
		})

		// rerank related routes
		httpRouter.POST("/rerank", middleware.RelayDownstreamGuard(), func(c *gin.Context) {
			controller.Relay(c, types.RelayFormatRerank)
		})

		// gemini relay routes
		httpRouter.POST("/engines/:model/embeddings", middleware.RelayDownstreamGuard(), func(c *gin.Context) {
			controller.Relay(c, types.RelayFormatGemini)
		})
		httpRouter.POST("/models/*path", middleware.RelayDownstreamGuard(), func(c *gin.Context) {
			controller.Relay(c, types.RelayFormatGemini)
		})

		// other relay routes
		httpRouter.POST("/moderations", middleware.RelayDownstreamGuard(), func(c *gin.Context) {
			controller.Relay(c, types.RelayFormatOpenAI)
		})

		// not implemented
		httpRouter.POST("/images/variations", controller.RelayNotImplemented)
		httpRouter.GET("/files", controller.RelayNotImplemented)
		httpRouter.POST("/files", controller.RelayNotImplemented)
		httpRouter.DELETE("/files/:id", controller.RelayNotImplemented)
		httpRouter.GET("/files/:id", controller.RelayNotImplemented)
		httpRouter.GET("/files/:id/content", controller.RelayNotImplemented)
		httpRouter.POST("/fine-tunes", controller.RelayNotImplemented)
		httpRouter.GET("/fine-tunes", controller.RelayNotImplemented)
		httpRouter.GET("/fine-tunes/:id", controller.RelayNotImplemented)
		httpRouter.POST("/fine-tunes/:id/cancel", controller.RelayNotImplemented)
		httpRouter.GET("/fine-tunes/:id/events", controller.RelayNotImplemented)
		httpRouter.DELETE("/models/:model", controller.RelayNotImplemented)
	}

	relayMjRouter := router.Group("/mj")
	relayMjRouter.Use(middleware.RouteTag("relay"))
	relayMjRouter.Use(middleware.SystemPerformanceCheck())
	relayMjRouter.Use(middleware.AttackModeGuard())
	relayMjRouter.Use(middleware.RelayRequestBodyLimit())
	relayMjRouter.Use(middleware.RelayResponseBodyLimit())
	relayMjRouter.Use(middleware.GlobalRelayRateLimit())
	relayMjRouter.Use(middleware.RelayRouteClassRateLimit())
	registerMjRouterGroup(relayMjRouter)

	relayMjModeRouter := router.Group("/:mode/mj")
	relayMjModeRouter.Use(middleware.RouteTag("relay"))
	relayMjModeRouter.Use(middleware.SystemPerformanceCheck())
	relayMjModeRouter.Use(middleware.AttackModeGuard())
	relayMjModeRouter.Use(middleware.RelayRequestBodyLimit())
	relayMjModeRouter.Use(middleware.RelayResponseBodyLimit())
	relayMjModeRouter.Use(middleware.GlobalRelayRateLimit())
	relayMjModeRouter.Use(middleware.RelayRouteClassRateLimit())
	registerMjRouterGroup(relayMjModeRouter)
	//relayMjRouter.Use()

	relaySunoRouter := router.Group("/suno")
	relaySunoRouter.Use(middleware.RouteTag("relay"))
	relaySunoRouter.Use(middleware.SystemPerformanceCheck())
	relaySunoRouter.Use(middleware.AttackModeGuard())
	relaySunoRouter.Use(middleware.RelayRequestBodyLimit())
	relaySunoRouter.Use(middleware.RelayResponseBodyLimit())
	relaySunoRouter.Use(middleware.GlobalRelayRateLimit())
	relaySunoRouter.Use(middleware.RelayRouteClassRateLimit())
	relaySunoRouter.Use(middleware.TokenAuth(), middleware.UserConcurrentLimit(), middleware.RelayGlobalConcurrentLimit(), middleware.RelayActiveConnectionLimit(), middleware.Distribute())
	{
		relaySunoRouter.POST("/submit/:action", middleware.RelayDownstreamGuard(), controller.RelayTask)
		relaySunoRouter.POST("/fetch", controller.RelayTaskFetch)
		relaySunoRouter.GET("/fetch/:id", controller.RelayTaskFetch)
	}

	relayGeminiRouter := router.Group("/v1beta")
	relayGeminiRouter.Use(middleware.RouteTag("relay"))
	relayGeminiRouter.Use(middleware.SystemPerformanceCheck())
	relayGeminiRouter.Use(middleware.AttackModeGuard())
	relayGeminiRouter.Use(middleware.RelayRequestBodyLimit())
	relayGeminiRouter.Use(middleware.RelayResponseBodyLimit())
	relayGeminiRouter.Use(middleware.GlobalRelayRateLimit())
	relayGeminiRouter.Use(middleware.RelayRouteClassRateLimit())
	relayGeminiRouter.Use(middleware.TokenAuth())
	relayGeminiRouter.Use(middleware.RelayDownstreamGuard())
	relayGeminiRouter.Use(middleware.UserConcurrentLimit())
	relayGeminiRouter.Use(middleware.RelayGlobalConcurrentLimit())
	relayGeminiRouter.Use(middleware.ModelRequestRateLimit())
	relayGeminiRouter.Use(middleware.RelayActiveConnectionLimit())
	relayGeminiRouter.Use(middleware.Distribute())
	{
		// Gemini API 路径格式: /v1beta/models/{model_name}:{action}
		relayGeminiRouter.POST("/models/*path", func(c *gin.Context) {
			controller.Relay(c, types.RelayFormatGemini)
		})
	}
}

func registerMjRouterGroup(relayMjRouter *gin.RouterGroup) {
	relayMjRouter.GET("/image/:id", middleware.RelayDownstreamGuard(), relay.RelayMidjourneyImage)
	relayMjRouter.Use(middleware.TokenAuth(), middleware.UserConcurrentLimit(), middleware.RelayGlobalConcurrentLimit(), middleware.RelayActiveConnectionLimit(), middleware.Distribute())
	{
		relayMjRouter.POST("/submit/action", middleware.RelayDownstreamGuard(), controller.RelayMidjourney)
		relayMjRouter.POST("/submit/shorten", middleware.RelayDownstreamGuard(), controller.RelayMidjourney)
		relayMjRouter.POST("/submit/modal", middleware.RelayDownstreamGuard(), controller.RelayMidjourney)
		relayMjRouter.POST("/submit/imagine", middleware.RelayDownstreamGuard(), controller.RelayMidjourney)
		relayMjRouter.POST("/submit/change", middleware.RelayDownstreamGuard(), controller.RelayMidjourney)
		relayMjRouter.POST("/submit/simple-change", middleware.RelayDownstreamGuard(), controller.RelayMidjourney)
		relayMjRouter.POST("/submit/describe", middleware.RelayDownstreamGuard(), controller.RelayMidjourney)
		relayMjRouter.POST("/submit/blend", middleware.RelayDownstreamGuard(), controller.RelayMidjourney)
		relayMjRouter.POST("/submit/edits", middleware.RelayDownstreamGuard(), controller.RelayMidjourney)
		relayMjRouter.POST("/submit/video", middleware.RelayDownstreamGuard(), controller.RelayMidjourney)
		//relayMjRouter.POST("/notify", controller.RelayMidjourney)
		relayMjRouter.GET("/task/:id/fetch", controller.RelayMidjourney)
		relayMjRouter.GET("/task/:id/image-seed", controller.RelayMidjourney)
		relayMjRouter.POST("/task/list-by-condition", controller.RelayMidjourney)
		relayMjRouter.POST("/insight-face/swap", middleware.RelayDownstreamGuard(), controller.RelayMidjourney)
		relayMjRouter.POST("/submit/upload-discord-images", middleware.RelayDownstreamGuard(), controller.RelayMidjourney)
	}
}
