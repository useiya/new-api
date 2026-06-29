# DDoS 安全方案 - 文件级改造计划

> 更新时间：2026-06-28  
> 对应方案：[`DDoS安全方案-落地改造清单.md`](./DDoS安全方案-落地改造清单.md)  
> 目标：把方案直接拆成可执行的代码任务

---


## 0. 当前实施状态（2026-06-28）

本轮已按文件级规范完成第一批落地：

- ✅ `middleware/relay_rate_limit.go`：新增 Relay 鉴权前全局 IP 限流与路由类别 IP 限流。
- ✅ `router/relay-router.go`：`/v1`、`/v1beta`、`/mj`、`/suno` 等 Relay 入口已在 `TokenAuth()` 之前挂载 Relay 限流。
- ✅ `common/constants.go`、`common/init.go`、`model/option.go`：新增 Relay 限流运行期配置与环境变量默认值。
- ✅ `web/default/src/features/system-settings/general/relay-security-section.tsx`：管理员页面新增 `Relay Security` 配置区，可配置开关和各路由类别阈值。
- ✅ `middleware/geo_filter.go`、`middleware/rate-limit.go` 及相关中间件：统一安全控制使用 `GetClientIP()`，依赖 Gin Trusted Proxies，避免直接信任伪造代理头。
- ✅ `main.go`：新增 `TRUSTED_PROXIES`、HTTP Server 超时、`MaxHeaderBytes`、`REQUIRE_REDIS_FOR_PUBLIC_RELAY` 启动保护。
- ✅ `middleware/relay_rate_limit_test.go`：新增 Relay 路由分类、禁用开关、IP 限流、类别独立桶测试。

已验证：

```bash
go test ./middleware ./router ./model ./common
go test .
go test ./...
cd web/default && bun run build
```

本轮继续完成：

- ✅ 请求体按路由分级限制：按 Relay class 设置解压后 body 上限。
- ✅ 压缩请求放大比保护：gzip/br 解压后大小超过倍率时拒绝读取。
- ✅ Attack Mode：管理员可一键收紧 rate/body/compression/active connection，并可临时禁用模型列表。
- ✅ Realtime / Streaming 活跃长连接槽位限制：按用户限制活跃实时/流式连接。
- ✅ Relay 限流/安全拒绝指标：复用 Prometheus `rate_limit_rejects_total` 记录 Relay 安全拒绝原因。

仍需部署层配合：

- ⏳ CDN / WAF / 高防规则、源站隐藏、Nginx/Ingress `limit_req` 等边缘防护仍需按部署环境配置。
- ⏳ Prometheus Alertmanager 告警规则需在运维侧接入。

## 1. 改造原则

本计划只关注**当前仓库实际需要动的文件**，不讨论抽象安全理论。

拆解原则：

1. **先做 Relay 鉴权前拦截**
2. **再做真实 IP 与 HTTP 连接治理**
3. **再做高成本接口分级**
4. **最后补监控和攻击模式**

---

## 2. P0 任务清单

## 配置入口约定

在开始写代码前，先约定配置来源：

### 放到管理员页面配置

适合进入 `System Settings` 的运行期策略：

- Relay 鉴权前限流开关 / 阈值
- Relay 路由类别限流阈值
- Attack Mode
- 高成本接口开关
- 请求体分类上限
- 系统默认用户并发限制（当前已实现）

建议前端位置：

- `web/default/src/features/system-settings/operations/`

建议新增区块：

- `DDoS Protection`
- 或 `Relay Security`

### 保留为 env / 启动配置

不建议放到页面热配置：

- `TRUSTED_PROXIES`
- HTTP server 超时
- `MaxHeaderBytes`
- `REQUIRE_REDIS_FOR_PUBLIC_RELAY`
- CDN / Nginx / WAF 规则

原因：

- 这些属于部署安全边界或进程级参数，不适合由页面动态修改。

## P0-1. Relay 鉴权前限流

### 目标

在 `TokenAuth()` 之前对 Relay 请求做基于 IP 的限流。

### 需要修改 / 新增的文件

#### 1）新增 `middleware/relay_rate_limit.go`

建议新增能力：

- `GlobalRelayRateLimit()`
- `RelayRouteClassRateLimit()`
- `RealtimeConnLimit()`（可选先留 stub）

建议实现方式：

- 复用当前 `middleware/rate-limit.go` 的 Redis / 内存限流风格
- 但**不要直接复用 `c.ClientIP()`**
- 统一改成调用新的真实 IP 获取函数

建议 key 设计：

- `rateLimit:relay:global:{ip}`
- `rateLimit:relay:{class}:{ip}`

其中 `class` 可取：

- `models`
- `text`
- `embedding`
- `image`
- `audio`
- `realtime`
- `task`

#### 2）修改 `router/relay-router.go`

当前问题：

- `/v1`、`/v1beta`、`/mj`、`/suno` 大多先 `TokenAuth()`，后续才做限制

建议改法：

- 在这些路由组上，先挂：
  - `GlobalRelayRateLimit()`
  - `RelayRouteClassRateLimit()`
- 再挂：
  - `TokenAuth()`
  - `UserConcurrentLimit()`
  - `ModelRequestRateLimit()`

建议顺序示例：

```go
relayV1Router.Use(middleware.RouteTag("relay"))
relayV1Router.Use(middleware.SystemPerformanceCheck())
relayV1Router.Use(middleware.GlobalRelayRateLimit())
relayV1Router.Use(middleware.RelayRouteClassRateLimit())
relayV1Router.Use(middleware.TokenAuth())
relayV1Router.Use(middleware.UserConcurrentLimit())
relayV1Router.Use(middleware.ModelRequestRateLimit())
```

#### 3）可选修改 `common/constants.go` / `common/init.go`

新增配置项：

- `RelayPreAuthRateLimitEnable`
- `RelayPreAuthRateLimitNum`
- `RelayPreAuthRateLimitDuration`

以及按类别限流的配置项。

### 验收标准

- 无效 token 洪泛会先命中 IP 限流
- 不需要先进入用户并发 / 模型限流逻辑
- `/v1`、`/v1beta`、`/mj`、`/suno` 都纳入治理

---

## P0-2. 真实 IP 与 Trusted Proxies 统一

### 目标

让所有限流、审计、地理位置过滤都基于一套真实 IP 规则。

### 需要修改 / 新增的文件

#### 1）修改 `main.go`

增加：

- `server.SetTrustedProxies(...)`

建议从环境变量读取：

- `TRUSTED_PROXIES`

#### 2）修改 `middleware/geo_filter.go`

当前已有：

- `GetRealIP(c)`

建议：

- 保留这套逻辑，但重命名或抽为更通用的：
  - `GetClientIP(c)` 或继续保留 `GetRealIP(c)`
- 补充注释说明 trusted proxies 依赖关系

#### 3）修改 `middleware/rate-limit.go`

当前问题：

- 直接使用 `c.ClientIP()`

建议改法：

- Redis key / memory key 改用统一 IP 获取函数

涉及函数：

- `redisRateLimiter`
- `memoryRateLimiter`

#### 4）排查其它直接 `c.ClientIP()` 的中间件

建议一起统一：

- 审计
- IP 白名单
- GeoFilter
- 访问日志中关键来源字段

### 验收标准

- 代理后场景下限流命中正确真实来源
- 伪造 `X-Forwarded-For` 不会绕过
- GeoFilter / 限流 / 审计 IP 一致

---

## P0-3. HTTP Server 超时治理

### 目标

降低慢 Header / 慢 Body / 空闲连接占用风险。

### 需要修改的文件

#### 修改 `main.go`

当前：

```go
err = server.Run(":" + port)
```

建议改为：

```go
srv := &http.Server{
    Addr:              ":" + port,
    Handler:           server,
    ReadHeaderTimeout: 5 * time.Second,
    ReadTimeout:       15 * time.Second,
    IdleTimeout:       60 * time.Second,
    MaxHeaderBytes:    1 << 20,
}
err = srv.ListenAndServe()
```

注意：

- `WriteTimeout` 暂不建议直接设置死值
- 该项目存在 streaming / realtime

### 验收标准

- 慢 Header 攻击被快速切断
- 慢 Body 请求不再长期占用连接
- 普通 streaming 不受影响

---

## P0-4. 请求体分级限制

### 目标

不要让文本接口继承图像 / 音频的高 body 限额。

### 需要修改 / 新增的文件

#### 1）修改 `middleware/gzip.go`

当前：

- 全局统一使用 `MAX_REQUEST_BODY_MB`

建议：

- 根据请求路径决定不同的 max body

建议抽函数：

- `getRelayBodyLimitMB(path string) int`

示例映射：

- `/v1/chat/completions` -> `RELAY_TEXT_MAX_BODY_MB`
- `/v1/embeddings` -> `RELAY_EMBEDDING_MAX_BODY_MB`
- `/v1/images/*` -> `RELAY_IMAGE_MAX_BODY_MB`
- `/v1/audio/*` -> `RELAY_AUDIO_MAX_BODY_MB`

#### 2）修改 `middleware/request_body_limit.go`

匿名接口继续保留更小限制。

#### 3）修改 `common/init.go`

新增环境变量读取：

- `RELAY_TEXT_MAX_BODY_MB`
- `RELAY_EMBEDDING_MAX_BODY_MB`
- `RELAY_IMAGE_MAX_BODY_MB`
- `RELAY_AUDIO_MAX_BODY_MB`

### 验收标准

- 文本接口大包直接 413
- 图像 / 音频接口允许各自合理范围
- 匿名接口默认更严格

---

## P0-5. Redis 生产强依赖策略

### 目标

公网 Relay 场景中，不允许关键限流 silently degraded。

### 需要修改的文件

#### 修改 `main.go`

在启动阶段增加检查：

- 若生产环境 + 启用公网 Relay + Redis 未启用
  - 拒绝启动
  - 或至少打印高危日志并显式进入降级模式

#### 可选修改 `common/init.go`

增加配置项：

- `REQUIRE_REDIS_FOR_PUBLIC_RELAY=true`

### 验收标准

- 生产环境误关 Redis 时，不会无感暴露公网服务

---

## 3. P1 任务清单

## P1-1. 路由成本分级

### 需要新增的文件

- `middleware/relay_route_class_limit.go`

### 目标

把路径归类为：

- `text`
- `embedding`
- `image`
- `audio`
- `realtime`
- `task`

并提供不同阈值。

### 可能需要修改的文件

- `router/relay-router.go`
- `common/init.go`
- `common/constants.go`

### 验收标准

- `/images/*` 比 `/chat/completions` 更严格
- `/realtime` 拥有独立治理逻辑

---

## P1-2. 长连接与 Realtime 保护

### 需要新增 / 修改的文件

- `middleware/relay_rate_limit.go`
- `router/relay-router.go`

### 能力目标

- 单 IP 最大 `/realtime` 连接数
- 单用户最大 streaming 并发
- 可选：单 token 最大长连接数

### 验收标准

- `/v1/realtime` 不会被单来源轻易占满

---

## P1-3. Attack Mode

### 需要修改的文件

- `model/option.go`
- `common/constants.go`
- 新增攻击模式控制中间件（可在 `middleware/` 下）

### 能力目标

攻击模式开启后支持：

- 收紧 Relay 限流
- 关闭 `/realtime`
- 禁用部分高成本接口
- 缩小 body 限额

### 验收标准

- 管理员能在攻击时快速切换系统姿态

---

## P1-4. 可观测性补齐

### 需要修改的文件

- `middleware/metrics.go`
- `middleware/stats.go`
- 可能新增 relay 限流命中统计

### 重点指标

- Relay 429
- Relay 503
- 路由分类 QPS
- Realtime 活跃连接
- 解压失败次数
- body 超限次数

---

## 4. P2 任务清单

## P2-1. 自适应限流

可能涉及：

- `middleware/performance.go`
- `middleware/relay_rate_limit.go`
- `common/system_status`

目标：

- 根据 CPU / 内存 / 活跃连接动态收紧阈值

## P2-2. 异常行为识别

可能涉及：

- 审计日志
- 访问日志
- 指标聚合

目标：

- 自动识别高频异常源

## P2-3. 黑名单联动

目标：

- 将应用层发现的恶意 IP / ASN 输出到边缘层治理流程

---

## 5. 建议实施顺序（按开发批次）

### Batch 1

1. `main.go`：HTTP 超时 + Redis 启动检查
2. `middleware/geo_filter.go`：统一真实 IP 函数
3. `middleware/rate-limit.go`：替换为统一真实 IP
4. `middleware/relay_rate_limit.go`：新增 Relay 鉴权前限流
5. `router/relay-router.go`：挂接新中间件

### Batch 2

1. `middleware/gzip.go`：按路径 body limit
2. `common/init.go` / `common/constants.go`：新增配置项
3. `middleware/relay_route_class_limit.go`：高成本路由分级

### Batch 3

1. Attack Mode
2. Realtime 独立限流
3. 指标和告警补齐

---

## 6. 每批完成后的验证动作

### Batch 1 验证

- 无效 token 洪泛是否先被鉴权前限流命中
- trusted proxies 是否正确生效
- 慢 Header / 慢 Body 是否被切断

### Batch 2 验证

- 大文本请求是否 413
- 图像 / 音频请求体上限是否正确
- `/images/*`、`/audio/*` 是否比文本接口更严格

### Batch 3 验证

- `/realtime` 是否可被单用户 / 单 IP 控制
- Attack Mode 是否能快速收紧系统入口
- Prometheus 指标是否可观测

---

## 7. 当前最值得先改的 5 个文件

如果只看 ROI，建议先做这 5 个：

1. `router/relay-router.go`
2. `middleware/relay_rate_limit.go`（新建）
3. `middleware/rate-limit.go`
4. `middleware/geo_filter.go`
5. `main.go`

这 5 个文件改完，系统的抗公网攻击能力会先上一个台阶。
