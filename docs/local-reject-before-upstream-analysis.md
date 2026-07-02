# 本地拒绝上游前场景分析

## 结论

系统已经具备一批“不上游”的本地拒绝能力，主要分布在路由前置保护、认证授权、并发限流、模型与渠道分发、请求体校验、敏感词、计费预扣费几个阶段。

当前缺口不是“完全没有本地拒绝”，而是规则分散、拒绝原因缺少统一审计字段、部分高成本或高风险场景仍可进一步前移到本地判定。

建议后续新增规则时遵循以下原则：

- 确定无效、无权限、无额度、无可用渠道的请求：直接本地拒绝。
- 高成本、高风险请求：优先本地拒绝，自动记录规则命中、用户、令牌、IP、模型、分组和阈值，便于管理员恢复或加白。
- 不确定但可疑的请求：先限流或降级；当命中强规则或连续命中时再拒绝。
- 所有新增拒绝规则必须发生在真正选择上游并发起请求之前。

## 当前已实现的本地拒绝场景

### 1. 路由级前置保护

主 Relay 路由在进入上游处理前串联了系统性能、攻击模式、请求体大小、响应体限制、预认证限流、Token 认证、用户并发、全局并发、模型请求限流、长连接限制等中间件。

代码位置：

- `/v1` 路由保护顺序：`router/relay-router.go:85`
- `/v1beta` 路由保护顺序：`router/relay-router.go:229`
- MJ / Suno 路由保护顺序：`router/relay-router.go:193`
- 未实现 API 直接返回 501：`router/relay-router.go:178`、`controller/relay.go:486`

已覆盖场景：

- 系统 CPU、内存、磁盘超过阈值时返回 503，不进入上游：`middleware/performance.go:13`
- 攻击模式下禁止模型列表或异常 Method：`middleware/relay_security.go:141`
- 按路由类型限制请求体大小：`middleware/relay_security.go:44`
- Relay 下游总开关关闭时返回 503：`middleware/relay_security.go:162`
- 未实现的 `/files`、`/fine-tunes`、`/images/variations` 等接口直接返回 501：`controller/relay.go:486`

### 2. 预认证和路由类型限流

系统在 TokenAuth 之前已经有 IP 维度的粗粒度和路由类型限流，可以拦住未认证洪泛流量。

代码位置：

- 全局 Relay 预认证限流：`middleware/relay_rate_limit.go:21`
- 按模型、文本、Embedding、图片、音频、实时、任务分类限流：`middleware/relay_rate_limit.go:37`
- 路由分类逻辑：`middleware/relay_rate_limit.go:99`

已覆盖场景：

- 单 IP 在 Relay 入口超过全局阈值，直接 429。
- 单 IP 在特定路由类型超过阈值，直接 429。
- 攻击模式下自动收紧限流阈值。

### 3. Token、用户和分组授权

TokenAuth 已经能在上游前拒绝无效身份和无权限身份。

代码位置：

- TokenAuth 主流程：`middleware/auth.go:323`
- Token 无效或数据库错误：`middleware/auth.go:379`
- Token IP 白名单限制：`middleware/auth.go:398`
- 用户被禁用：`middleware/auth.go:421`
- Token 指定分组但用户不可用：`middleware/auth.go:429`
- 分组已弃用：`middleware/auth.go:437`
- Token 模型限制写入上下文：`middleware/auth.go:456`

已覆盖场景：

- 缺失、伪造、过期或不存在的 Token。
- Token 限制 IP 与访问来源不匹配。
- 用户已被封禁或禁用。
- Token 指定的分组用户无权访问。
- Token 指定分组已废弃。

### 4. 并发和请求频率限制

认证后、上游前已有用户并发、全局 Relay 并发、模型请求频率、长连接并发限制。

代码位置：

- 用户级并发限制：`middleware/concurrent_limit.go:45`
- 全局 Relay 并发限制：`middleware/concurrent_limit.go:109`
- 模型请求限流：`middleware/model-rate-limit.go:166`
- Realtime / Stream 长连接限制：`middleware/relay_security.go:183`

已覆盖场景：

- 用户并发超过自身配置或系统默认配置。
- 全局 Relay 并发超过系统配置。
- 用户或分组模型请求数超过配置。
- Realtime 或流式请求活跃连接数超过配置。

### 5. 模型、分组和渠道分发

分发器会在上游前完成模型、分组、Token 模型白名单、指定渠道、可用渠道检查。

代码位置：

- Distribute 主流程：`middleware/distributor.go:32`
- 请求无法解析模型：`middleware/distributor.go:36`
- 指定渠道 ID 无效或渠道已禁用：`middleware/distributor.go:41`
- Token 模型白名单拒绝：`middleware/distributor.go:58`
- 模型名缺失：`middleware/distributor.go:79`
- Playground 指定分组无权访问：`middleware/distributor.go:87`
- 找不到满足分组和模型的渠道：`middleware/distributor.go:133`
- 无可用渠道：`middleware/distributor.go:154`

已覆盖场景：

- 请求体中没有模型名。
- Token 启用了模型限制，但请求模型不在白名单。
- 指定渠道不存在、不可用或已禁用。
- 指定分组用户无权访问。
- 当前分组和模型没有任何可用渠道。

### 6. 请求体和协议校验

进入 Relay handler 后，系统先解析并校验请求，再生成计费和上游信息；校验失败不会进入上游 retry loop。

代码位置：

- Relay handler 上游前校验流程：`controller/relay.go:85`
- 请求解析和校验失败：`controller/relay.go:126`
- 请求体过大映射 413：`controller/relay.go:128`
- 各协议请求校验入口：`relay/helper/valid_request.go:21`
- Audio 模型必填：`relay/helper/valid_request.go:58`
- Rerank query / documents 必填：`relay/helper/valid_request.go:80`
- Embedding input 必填：`relay/helper/valid_request.go:97`
- Responses model / input 必填：`relay/helper/valid_request.go:117`
- 图片模型和尺寸校验：`relay/helper/valid_request.go:143`

已覆盖场景：

- 非法 JSON、multipart、form 请求。
- 必填字段缺失。
- 图片尺寸格式错误或模型不支持的尺寸。
- Rerank 缺少 query 或 documents。
- Embedding 缺少 input。
- Responses 缺少 model 或 input。

### 7. 敏感词和内容安全

请求进入上游前会按配置做敏感词检查。

代码位置：

- 敏感词检测开关和执行：`controller/relay.go:143`
- 命中敏感词后直接返回：`controller/relay.go:153`

已覆盖场景：

- Prompt 或组合文本命中敏感词。

### 8. 计费、额度和预扣费

上游 retry loop 在 `controller/relay.go:207` 才开始。此前系统已经完成 Token 估算、价格计算和预扣费。

代码位置：

- Token 估算失败：`controller/relay.go:162`
- 模型价格计算失败：`controller/relay.go:170`
- 预扣费失败：`controller/relay.go:181`
- 用户余额不足：`service/billing_session.go:368`
- 用户余额小于预扣费额度：`service/billing_session.go:380`
- 订阅预扣费路径：`service/billing_session.go:398`
- 旧版额度预扣逻辑：`service/pre_consume_quota.go:33`
- 令牌额度预扣失败：`service/pre_consume_quota.go:66`

已覆盖场景：

- 无法估算请求 Token。
- 无法计算模型价格。
- 用户余额不足。
- 用户余额小于预扣金额。
- 令牌额度不足。
- 订阅额度预扣失败后按计费偏好回退或拒绝。

## 建议新增的本地拒绝场景

### P0：高成本参数包络

建议在请求校验后、价格计算前增加统一参数包络检查：

- `max_tokens`、`max_completion_tokens`、`n`、图片数量、图片尺寸、音频输入长度、rerank documents 数量和长度超过系统阈值。
- 流式请求指定超长输出或超高并发参数。
- 多模态请求包含过大的 base64、过多图片或过多文件引用。

处理建议：

- 超过硬阈值直接 400 / 413。
- 超过用户或分组阈值直接 403 / 429。
- 记录 `rule_id=cost_parameter_envelope`、模型、参数名、阈值、实际值。

### P0：模型能力不匹配

建议维护模型能力表，在本地拒绝不可能成功的请求：

- 文本模型请求图片生成、Embedding、Rerank、Audio。
- 非 vision 模型请求图片输入。
- 不支持 tools、response_format、reasoning、audio、stream_options 的模型却传入对应参数。
- 模型被标记为仅 Claude / OpenAI / Gemini 路径可用，但请求路径不匹配。

处理建议：

- 能力明确不支持时直接 400。
- 能力未知但风险较低时可以放行或只告警。

### P0：重复本地校验失败

建议按 IP、Token、用户记录短窗口内的本地校验失败：

- 连续非法 JSON。
- 连续缺少必填字段。
- 连续请求不存在模型。
- 连续请求无权限分组或无权限模型。

处理建议：

- 短时间内超过阈值后直接 429。
- 记录最近失败原因样本，便于识别脚本探测。

### P0：额度风险提前拒绝

当前系统已有预扣费，但还可以在进入复杂 Token 估算和分发前做轻量拒绝：

- 用户余额为 0 或负数。
- Token 剩余额度为 0 或负数。
- 订阅已过期且钱包余额不足。
- 用户被设置为欠费冻结。

处理建议：

- 这些状态可在 TokenAuth 后立即拒绝，减少后续模型解析、分发和估算开销。

### P1：渠道健康和冷却保护

当前无可用渠道会拒绝，但建议在上游前更早识别“已知不可用”的渠道状态：

- 渠道处于冷却中。
- 渠道近期连续 401 / 403 / 429 / 5xx。
- 渠道余额不足或密钥失效已被系统标记。
- 当前分组所有渠道都处于冷却或禁用。

处理建议：

- 对明确不可用渠道不再尝试上游。
- 对全组不可用直接 503，避免无意义重试。

### P1：异常来源和 Token 行为

建议新增轻量风控规则：

- 同一 Token 短时间跨大量 IP、ASN 或国家地区。
- 同一 IP 使用大量不同 Token。
- 同一用户大量创建短生命周期 Token 后高频调用。
- 请求 User-Agent、Referer、Origin 异常或缺失且命中其他风险信号。

处理建议：

- 高置信命中直接 403 / 429。
- 中置信命中先限流。
- 自动写入风控日志，支持管理员加白。

### P1：Realtime 和流式成本保护

Realtime 和长连接请求成本和资源占用更高，建议新增专门规则：

- 用户或 Token 的 Realtime 会话数超过阈值。
- 单会话持续时间超过阈值。
- 单会话消息数、输入字节数或音频帧数超过阈值。
- 免费或低等级分组禁止 Realtime。

处理建议：

- 会话建立前可判断的直接拒绝。
- 会话中超限的主动关闭并记录原因。

### P2：账号共享和转售指标

建议用于后台风控，不建议一开始强拒绝：

- 同账号多地域同时高频调用。
- Token 命名、调用模型、IP 分布疑似转售。
- 低余额账户持续打满并发。

处理建议：

- 默认告警和限流。
- 连续命中后再自动拒绝或冻结。

### P2：Prompt Abuse 本地规则

敏感词已有基础能力，但可扩展为更精细的本地规则：

- 明确要求绕过平台限制、批量撞库、凭证窃取、恶意代码生成。
- 命中平台禁止业务关键词。
- 大量重复模板化违规 Prompt。

处理建议：

- 高置信规则直接拒绝。
- 普通敏感词继续按现有配置处理。

## 建议统一的拒绝审计字段

当前拒绝逻辑分散，建议新增统一本地拒绝事件记录，字段至少包含：

- `request_id`
- `rule_id`
- `action`: `reject` / `rate_limit` / `degrade`
- `stage`: `pre_auth` / `auth` / `distribute` / `validate` / `billing` / `risk`
- `user_id`
- `token_id`
- `ip`
- `path`
- `route_class`
- `model`
- `group`
- `channel_id`
- `reason`
- `threshold`
- `observed_value`
- `whitelist_hit`
- `created_at`

这样可以满足“高风险直接拒绝，但要自动记录上下文，便于管理员恢复或加白”的要求。

## 落地优先级

1. P0 高成本参数包络：最直接降低上游扣费风险。
2. P0 模型能力不匹配：减少必然失败的上游请求。
3. P0 重复本地校验失败：压制探测和错误脚本。
4. P0 额度风险提前拒绝：把一部分计费拒绝前移。
5. P1 渠道健康和冷却保护：降低已知故障渠道的无效上游尝试。
6. P1 Realtime / Stream 成本保护：降低长连接资源和费用风险。
7. P1 异常来源和 Token 行为：需要观察窗口和白名单配套。
8. P2 账号共享、Prompt Abuse 精细化：建议先告警，再逐步转拒绝。

## 验收标准

- 每一类新增拒绝规则都必须能证明发生在上游请求之前。
- 命中拒绝时必须返回稳定错误码和可理解错误信息。
- 命中高风险拒绝时必须生成审计事件。
- 管理员可以按用户、Token、IP、规则、时间范围检索拒绝事件。
- 支持对用户、Token、IP、规则加白或调整阈值。
- 对现有合法调用保持兼容，只有命中明确规则才拒绝。

