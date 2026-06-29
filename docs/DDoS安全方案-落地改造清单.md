# new-api DDoS 安全方案（重构版）

> 更新时间：2026-06-28  
> 状态：基于当前仓库现状重新梳理  
> 适用范围：公网部署的 `new-api`，尤其是暴露 `/v1`、`/v1beta`、`/mj`、`/suno` 等 Relay 能力的场景

---


## 0. 当前落地状态（2026-06-28）

### 已落地

- ✅ Relay 鉴权前限流：在 `TokenAuth()` 前按客户端 IP 做全局限流。
- ✅ Relay 路由成本分级限流：按 `models`、`text`、`embedding`、`image`、`audio`、`realtime`、`task` 独立限流。
- ✅ 管理员页面配置：`System Settings -> Operations -> Relay Security` 可配置 Relay 限流开关与各类别阈值。
- ✅ 真实 IP 统一：安全相关中间件统一使用 `GetClientIP()`，并通过 `TRUSTED_PROXIES` 显式配置可信代理。
- ✅ HTTP Server 超时：新增 `ReadHeaderTimeout`、`ReadTimeout`、`IdleTimeout`、`MaxHeaderBytes`。
- ✅ Redis 生产保护：`REQUIRE_REDIS_FOR_PUBLIC_RELAY=true` 且生产环境未启 Redis 时启动失败。
- ✅ 回归测试：新增 Relay 限流单测，并通过全量 Go 测试与 default 前端构建。

### 本轮继续完成

- ✅ 文本/图片/音频等请求体上限按路由细分。
- ✅ gzip/br 解压放大比保护。
- ✅ Attack Mode 一键收紧策略。
- ✅ Realtime/Streaming 活跃连接数限制。
- ✅ Relay 限流命中与安全拒绝指标记录。

### 仍需部署层配合

- ⏳ CDN / WAF / 高防规则、源站隐藏、Nginx/Ingress `limit_req` 等边缘防护。
- ⏳ Prometheus Alertmanager 告警规则和应急值班流程。

## 1. 方案目标

这份方案的目标不是“只在应用里加几个限流”，而是把 `new-api` 的抗攻击能力拆成一套可落地的分层防护体系：

1. **在边缘挡住大流量和明显恶意请求**
2. **在代理层做削峰和连接治理**
3. **在应用层做鉴权前拦截、成本分级、并发保护**
4. **在监控层做告警、切换、应急响应**

核心原则：

- **能在前面拦的，不留到后面**
- **能按成本分级的，不搞一个阈值打天下**
- **未鉴权流量按 IP / 路由治理，已鉴权流量按用户 / 令牌 / 路由治理**
- **生产公网 Relay 不接受“关键防护静默失效”**

---

## 2. 威胁模型

针对 `new-api`，需要重点考虑的不是单一“DDoS”概念，而是几类不同攻击面：

### 2.1 L3 / L4 大流量攻击

特点：

- SYN flood
- UDP flood
- 大带宽打满
- 源站 IP 被直接暴露后被持续轰炸

结论：

- **应用层无法单独解决**
- 必须依赖 **CDN / WAF / 高防 / 云 Anti-DDoS**

### 2.2 HTTP Flood / 鉴权前打爆

特点：

- 高频打 `/v1/*`
- 大量无效 token / 随机 header
- 让应用先做鉴权、查缓存、查 Redis、查 DB，再被动拒绝

当前风险：

- Relay 主链路缺少统一的**鉴权前限流**

### 2.3 高成本接口滥用

特点：

- 重压 `/images/*`、`/audio/*`、`/realtime`
- 资源消耗远高于 `/models`、`/embeddings`
- 容易拖死上游额度、连接池、线程、带宽

当前风险：

- Relay 缺少统一的**按接口成本分级**策略

### 2.4 慢连接 / 慢 Header / 慢 Body

特点：

- Header 发得极慢
- Body 发得极慢
- 保持连接不释放

当前风险：

- 当前 `main.go` 直接 `server.Run()`，**未显式设置 HTTP server 超时**

### 2.5 大包 / 压缩炸弹 / 解压放大

特点：

- 超大请求体
- gzip / br 高压缩比 payload
- 占用内存和解析成本

当前风险：

- 当前全局 `MAX_REQUEST_BODY_MB` 默认 **128MB**
- 虽然已有限制，但**缺少按路由分类**

### 2.6 长连接 / Realtime / Streaming 占满

特点：

- `/v1/realtime` 长连接长期占用
- 流式输出连接数高、持续时间长
- 在高并发下容易把连接、goroutine、上游会话占满

当前风险：

- 当前没有统一的**长连接分层限额**

### 2.7 伪造真实 IP / 代理链绕过

特点：

- 伪造 `X-Forwarded-For`
- CDN / Nginx / Ingress 透传链不统一
- 限流命中在错误 IP 上

当前风险：

- 当前仓库已有 `GetRealIP()`，但大量限流逻辑仍直接使用 `c.ClientIP()`
- 未看到统一 `SetTrustedProxies`

---

## 3. 当前仓库现状

以下结论基于当前代码结构整理。

## 3.1 已有防护能力

### 应用层已有能力

- **系统过载保护**：`middleware/performance.go`
  - 根据 CPU / 内存 / 磁盘阈值返回 `503`
- **请求体解压与大小限制**：`middleware/gzip.go`
  - 支持 `gzip` / `br`
  - 解压后走 `http.MaxBytesReader`
  - 默认受 `MAX_REQUEST_BODY_MB` 控制
- **匿名请求体限制**：`middleware/request_body_limit.go`
  - 匿名接口默认 body 限制更小
- **全局 Web / API / Critical 限流**：`middleware/rate-limit.go`
  - `GlobalWebRateLimit()`
  - `GlobalAPIRateLimit()`
  - `CriticalRateLimit()`
- **用户级请求并发限制**：`middleware/concurrent_limit.go`
  - Redis 计数
  - 规则：**用户单独配置 > 系统默认值 > 不限制**
- **模型请求限流**：`middleware/model-rate-limit.go`
  - 已鉴权后生效
- **活跃连接统计**：`middleware/stats.go`
- **会话并发限制**：`middleware/session_timeout.go`
  - 这是账号设备会话限制，不是 Relay 请求 DDoS 主防线
- **GeoIP 过滤与真实 IP 辅助函数**：`middleware/geo_filter.go`

### 观测能力

- `middleware.PrometheusMetrics()`
- `/metrics` 暴露 Prometheus 指标（RootAuth 保护）

---

## 3.2 当前核心缺口

### 缺口 1：Relay 缺少统一的鉴权前限流

当前 `/v1` 主链路顺序大致为：

1. `SystemPerformanceCheck()`
2. `TokenAuth()`
3. `UserConcurrentLimit()`
4. `ModelRequestRateLimit()`

问题：

- 恶意请求会先进入鉴权和后续逻辑
- 攻击流量会先消耗：
  - token 校验
  - Redis / 缓存
  - 用户数据加载
  - DB / 内部对象构造

结论：

- **未鉴权流量必须先做 IP / 路由级拦截**

### 缺口 2：Relay 没有独立限流体系

当前：

- `/api` 有 `GlobalAPIRateLimit()`
- `/web` 有 `GlobalWebRateLimit()`
- `/dashboard` 有 `GlobalAPIRateLimit()`

但：

- `/v1`
- `/v1beta`
- `/mj`
- `/suno`

没有一套独立的、面向 Relay 的限流入口。

### 缺口 3：真实 IP 链路未统一

当前存在两套思路：

- 一部分逻辑直接 `c.ClientIP()`
- 一部分逻辑可走 `GetRealIP()`

如果前置有 CDN / Nginx / Ingress：

- 没有统一 trusted proxy 策略
- 限流可能打在错误 IP 上
- 攻击者可能利用头部伪造绕过

### 缺口 4：HTTP Server 缺少超时治理

当前 `main.go` 使用：

```go
err = server.Run(":" + port)
```

未显式设置：

- `ReadHeaderTimeout`
- `ReadTimeout`
- `IdleTimeout`
- `MaxHeaderBytes`

这对慢连接攻击不友好。

### 缺口 5：请求体限制过于全局

当前：

- `MAX_REQUEST_BODY_MB` 默认 128MB

问题：

- 文本请求不该和音频 / 图像共用一个大阈值
- `/realtime`、`/chat/completions`、`/embeddings` 应更严格

### 缺口 6：长连接与高成本接口没有单独保护

尤其是：

- `/v1/realtime`
- streaming
- `/mj/*`
- `/suno/*`

这些接口更适合做：

- 单 IP 限额
- 单用户限额
- 单 token 限额
- 单路由限额

而不是只依赖普通 RPM。

### 缺口 7：生产环境对 Redis 依赖没有强约束

当前关键能力依赖 Redis：

- 用户级并发限制
- 会话并发限制

但 Redis 缺失时会出现静默降级。

公网 Relay 场景下，这个风险过高。

---

## 4. 防护总架构

建议使用四层模型：

### 第 1 层：边缘层

- CDN
- WAF
- Anti-DDoS

作用：

- 清洗大流量攻击
- 隐藏源站
- 对恶意区域、恶意 ASN、恶意 UA 先拦

### 第 2 层：代理层

- Nginx / Ingress / LB

作用：

- 限速
- 限连接
- 限 body
- 限 keepalive
- 统一真实 IP 头

### 第 3 层：应用层

- 鉴权前限流
- 鉴权后并发限制
- 模型请求限流
- 高成本接口开关
- 过载保护

### 第 4 层：监控与应急层

- Prometheus
- 告警
- 攻击模式切换
- 黑名单联动

---

## 5. 限制策略怎么分层

这个系统不适合只做“全局限流”或只做“用户限流”，而应该是**组合策略**。

## 5.1 鉴权前：按 IP + 路由分类

用于处理：

- 未登录请求
- 无效 token
- 扫描器
- HTTP flood

适用对象：

- `/v1/*`
- `/v1beta/*`
- `/mj/*`
- `/suno/*`
- 登录 / 注册 / 重置密码类接口

建议键：

- `IP`
- `IP + 路由类别`

## 5.2 鉴权后：按用户并发

用于处理：

- 单个用户把系统并发吃满
- 用户有多个 Key / Token 时的总量控制

当前已具备：

- `UserConcurrentLimit()`

建议保留为核心主线。

## 5.3 鉴权后：按模型请求频率

用于处理：

- 某个用户短时间高频刷请求
- 失败请求轰炸

当前已具备：

- `ModelRequestRateLimit()`

## 5.4 长连接 / 高成本路由：单独限额

用于处理：

- `/v1/realtime`
- streaming
- `/images/*`
- `/audio/*`
- `/mj/*`
- `/suno/*`

建议同时看：

- IP
- 用户
- token（长连接场景可选）

---

## 6. 分层落地方案

## 6.1 边缘层方案

### 目标

- 源站不裸奔
- 大流量先在边缘清洗
- 公开站点与 Relay 入口分开治理

### 建议动作

1. 接入 Cloudflare / AWS Shield / 云高防 / 云 WAF
2. 源站仅允许 CDN / WAF 回源
3. 禁止直接公网访问源站
4. 对以下路径做边缘规则：
   - `/v1/*`
   - `/v1beta/*`
   - `/mj/*`
   - `/suno/*`
5. 登录、注册、找回密码等入口启用 challenge / bot 防护
6. 静态资源缓存到边缘，减少源站压力

### 边缘层建议重点

- **源站 IP 隐藏**
- **国家 / ASN / 机器人策略**
- **路径级 rate limit**
- **挑战页**

---

## 6.2 代理层方案

### 目标

在进入 Go 应用前先做第二层削峰。

### 建议动作

1. `/v1/*` 启用 `limit_req`
2. `/realtime` 启用 `limit_conn`
3. 设置 `client_max_body_size`
4. 设置：
   - `client_header_timeout`
   - `client_body_timeout`
   - `keepalive_timeout`
5. 图像 / 音频 / realtime 单独路径分组
6. 统一真实 IP 透传头

### 推荐路径分组

#### 低成本

- `/v1/models`
- `/v1/embeddings`

#### 中成本

- `/v1/completions`
- `/v1/chat/completions`
- `/v1/responses`

#### 高成本

- `/v1/images/*`
- `/v1/audio/*`
- `/v1/realtime`
- `/mj/*`
- `/suno/*`

---

## 6.3 应用层方案

## P0：必须优先完成

### P0-1. 增加 Relay 鉴权前限流

#### 目标

在 `TokenAuth()` 之前就拦截明显恶意请求。

#### 建议新增

- `middleware/relay_rate_limit.go`

建议至少实现：

- `GlobalRelayRateLimit()`
- `RelayRouteClassRateLimit()`

#### 推荐中间件顺序

```go
relayV1Router.Use(middleware.SystemPerformanceCheck())
relayV1Router.Use(middleware.GlobalRelayRateLimit())      // 鉴权前 IP 限流
relayV1Router.Use(middleware.RelayRouteClassRateLimit())  // 鉴权前按路由类别限流
relayV1Router.Use(middleware.TokenAuth())
relayV1Router.Use(middleware.UserConcurrentLimit())
relayV1Router.Use(middleware.ModelRequestRateLimit())
```

同样思路应用到：

- `/v1`
- `/v1beta`
- `/mj`
- `/suno`

### P0-2. 为 Relay 建立独立限流体系

不要复用普通后台 API 限流，Relay 要单独建模。

建议配置项：

```env
RELAY_PREAUTH_RATE_LIMIT_ENABLE=true
RELAY_PREAUTH_RATE_LIMIT_NUM=60
RELAY_PREAUTH_RATE_LIMIT_DURATION=60
```

并按路由分类再细分。

### P0-3. 统一真实 IP 与 Trusted Proxies

#### 目标

- 所有限流都打在同一套真实 IP 上
- 避免 XFF 伪造绕过

#### 建议动作

1. 启动时配置 `SetTrustedProxies`
2. 提供统一 `GetClientIP()`（可复用 `GetRealIP()` 思路）
3. 以下逻辑统一改用它：
   - 限流
   - 审计
   - GeoFilter
   - IP 白名单

建议配置项：

```env
TRUSTED_PROXIES=127.0.0.1,10.0.0.0/8,172.16.0.0/12
```

### P0-4. 显式配置 HTTP Server 超时

建议改为显式 `http.Server`：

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

说明：

- `WriteTimeout` 需谨慎，避免误伤 streaming / realtime

### P0-5. 请求体按路由分级

当前全局 `MAX_REQUEST_BODY_MB=128` 偏大。

建议拆分：

```env
RELAY_TEXT_MAX_BODY_MB=8
RELAY_EMBEDDING_MAX_BODY_MB=4
RELAY_IMAGE_MAX_BODY_MB=16
RELAY_AUDIO_MAX_BODY_MB=32
RELAY_ANON_MAX_BODY_KB=256
```

建议起步值：

- 文本：8~16MB
- embedding：1~4MB
- 图像：16MB
- 音频：16~32MB
- 匿名接口：更小

### P0-6. 压缩请求补充放大比保护

当前已有：

- gzip / br 解压
- 解压后 body 大小限制

建议继续补：

1. 压缩前后比例阈值
2. 对不需要压缩上传的接口直接拒绝 `Content-Encoding`
3. 记录：
   - 解压失败
   - 解压超限
   - 异常中止

### P0-7. 生产环境强依赖 Redis

公网 Relay 下建议：

- Redis 未启用时：
  - **拒绝启动**
  - 或进入明确的高危模式并强告警

原因：

- 用户级并发限制依赖 Redis
- 会话并发限制依赖 Redis

不能接受“保护失效但服务照常暴露公网”。

---

## P1：第二阶段

### P1-1. 按接口成本分级限流

建议新增：

- `middleware/relay_route_class_limit.go`

路由类别：

- `text`
- `embedding`
- `image`
- `audio`
- `realtime`
- `task`

目标：

- 高成本接口更严格
- 避免图像 / 音频流量拖死文本主链路

### P1-2. 增加 Attack Mode

攻击模式建议支持：

- 降低 Relay 限流阈值
- 关闭 `/realtime`
- 暂停图像 / 音频高成本接口
- 收紧 body 限制
- 收紧地区访问策略
- 暂停创建新 token

### P1-3. 长连接单独保护

重点接口：

- `/v1/realtime`
- streaming
- `/mj/*`
- `/suno/*`

建议增加：

- 单 IP 最大长连接数
- 单用户最大 streaming 并发
- 单 token 最大长连接数
- 空闲连接自动断开
- 独立指标与告警

### P1-4. 完善监控与告警

建议重点补充指标：

- 429 数量
- 503 数量
- 各路由 QPS
- 各路由 P95 / P99
- 鉴权失败数
- 限流命中数
- 请求体大小分布
- 解压失败次数
- 活跃连接数
- WebSocket / streaming 活跃数
- 单 IP / 单用户 top N

---

## P2：第三阶段

### P2-1. 自适应限流

根据以下状态动态收紧：

- 活跃连接数
- CPU / 内存
- Redis RTT
- 上游响应时间

### P2-2. 异常行为识别

自动识别：

- 高频鉴权失败
- 同 IP / 同 ASN 探测
- 高频高成本接口访问
- 大量短连接
- 异常大上下文请求

### P2-3. 黑名单联动

将应用层识别出的恶意来源同步到：

- CDN / WAF
- 代理层 deny / map

---

## 7. 推荐配置项

```env
TRUSTED_PROXIES=

RELAY_PREAUTH_RATE_LIMIT_ENABLE=true
RELAY_PREAUTH_RATE_LIMIT_NUM=60
RELAY_PREAUTH_RATE_LIMIT_DURATION=60

RELAY_TEXT_RATE_LIMIT_NUM=30
RELAY_TEXT_RATE_LIMIT_DURATION=60

RELAY_HIGH_COST_RATE_LIMIT_NUM=10
RELAY_HIGH_COST_RATE_LIMIT_DURATION=60

RELAY_WS_CONN_LIMIT_PER_IP=2
RELAY_WS_CONN_LIMIT_PER_TOKEN=2
RELAY_WS_CONN_LIMIT_PER_USER=2

RELAY_TEXT_MAX_BODY_MB=8
RELAY_EMBEDDING_MAX_BODY_MB=4
RELAY_IMAGE_MAX_BODY_MB=16
RELAY_AUDIO_MAX_BODY_MB=32

ATTACK_MODE=false
ATTACK_MODE_DISABLE_REALTIME=true
ATTACK_MODE_DISABLE_IMAGE=false
ATTACK_MODE_DISABLE_AUDIO=false
```

---

## 8. 配置来源分层（哪些做成页面配置，哪些不要）

这部分需要明确：**并不是所有 DDoS 配置都适合放到管理员页面**。

建议分成三类：

### 8.1 适合做成管理员页面配置（运行期策略）

这类配置特点：

- 业务安全策略
- 需要按运营情况动态调节
- 可以热更新
- 不直接影响底层信任边界

推荐放到后台页面配置：

#### Relay 限流策略

- `RELAY_PREAUTH_RATE_LIMIT_ENABLE`
- `RELAY_PREAUTH_RATE_LIMIT_NUM`
- `RELAY_PREAUTH_RATE_LIMIT_DURATION`
- 各路由类别限流值：
  - text
  - embedding
  - image
  - audio
  - realtime
  - task

#### 高成本接口开关

- 是否允许 `/v1/realtime`
- 是否允许图像接口
- 是否允许音频接口
- 是否允许任务类接口（如 `/mj`、`/suno`）

#### 攻击模式开关

- `ATTACK_MODE`
- `ATTACK_MODE_DISABLE_REALTIME`
- `ATTACK_MODE_DISABLE_IMAGE`
- `ATTACK_MODE_DISABLE_AUDIO`

#### 用户级并发策略

- 系统默认用户并发限制
- （这个项目里已经支持页面配置）

#### 可运营化的请求体策略

- 匿名请求体大小
- 文本 / embedding / image / audio 请求体上限

> 这类配置适合进入 `System Settings`，因为管理员确实可能需要根据攻击强度、用户规模、上游额度情况进行动态调节。

### 8.2 不建议做成页面配置，建议保留为 env / 启动配置

这类配置特点：

- 基础设施信任边界
- 影响底层网络 / 连接行为
- 需要重启生效更合理
- 不适合在页面上热切换

建议保留为 env / 启动配置：

#### 真实 IP 信任链

- `TRUSTED_PROXIES`

原因：

- 这本质上是“你信任哪些前置代理”的安全边界
- 不应随便在后台页面热改

#### HTTP Server 超时与头部限制

- `ReadHeaderTimeout`
- `ReadTimeout`
- `IdleTimeout`
- `MaxHeaderBytes`

原因：

- 这是进程级 / 连接级参数
- 应由启动配置统一控制

#### Redis 强依赖策略

- `REQUIRE_REDIS_FOR_PUBLIC_RELAY`

原因：

- 这是部署安全兜底，不应由普通后台配置轻易关闭

#### 边缘层 / 代理层参数

- CDN / WAF 规则
- Nginx `limit_req`
- Nginx `limit_conn`
- 源站白名单

原因：

- 这些本来就不属于应用后台配置域

### 8.3 建议采用“双层配置”的项目

有些配置最适合采用：

- **env 作为安全默认值**
- **管理员页面作为运行期覆盖值**

可以考虑双层的项：

- Relay 各类限流阈值
- 高成本接口开关
- 请求体分类上限

推荐规则：

```text
env 默认值
   ↓
页面配置覆盖值（如有）
   ↓
最终生效值
```

这样既保证部署时有安全默认值，也允许管理员在线调优。

---

## 9. 页面配置的实现建议

如果要做管理员页面配置，建议沿用本项目现有模式：

### 后端

- `model/option.go`
  - 注册 OptionMap
  - 在 `updateOptionMap` 中同步运行时变量
- `controller/option.go`
  - 复用已有 `GetOptions` / `UpdateOption`
- `common/constants.go`
  - 放运行时变量

### 前端

建议放在：

- `web/default/src/features/system-settings/operations/`

可以新增一个区块，比如：

- `Relay Security`
- 或 `DDoS Protection`

推荐页面可配项：

1. Relay 鉴权前限流开关
2. Relay 鉴权前限流阈值
3. 各路由类别限流阈值
4. 攻击模式开关
5. 高成本接口开关
6. 请求体分类上限

---

## 10. 实施优先级

### 第一批：本周必须做

1. Relay 鉴权前限流
2. Relay 独立限流体系
3. 统一真实 IP / Trusted Proxies
4. HTTP Server 超时治理
5. Redis 生产强依赖策略

### 第二批：紧随其后

1. 请求体按路由分级
2. `/realtime` / streaming 独立保护
3. Attack Mode
4. 限流和连接监控补齐

### 第三批：进阶优化

1. 自适应限流
2. 异常行为识别
3. 边缘黑名单联动

---

## 11. 验收清单

### 功能验收

- [ ] Relay 未鉴权请求先命中 IP / 路由级限流
- [ ] `/v1`、`/v1beta`、`/mj`、`/suno` 都有独立 Relay 限流
- [ ] 高成本接口阈值独立
- [ ] trusted proxies 生效
- [ ] 真实 IP 获取逻辑统一
- [ ] 大请求体能返回 `413`
- [ ] gzip / br 异常包能被拒绝
- [ ] streaming / realtime 不被普通读超时误伤
- [ ] Redis 缺失时生产行为明确

### 压测验收

建议覆盖：

1. 普通高并发压测
2. 慢 Header / 慢 Body
3. 大包上传
4. gzip / br 异常压缩包
5. `/v1/realtime` 并发长连接
6. 伪造 `X-Forwarded-For` 绕过测试
7. 高频无效 token 洪泛

---

## 12. 一句话结论

`new-api` 当前已经有一部分应用层保护能力，但**真正的短板不在“有没有限流”，而在“Relay 缺少鉴权前拦截、真实 IP 未统一、HTTP 连接治理缺失、以及高成本接口没有独立策略”**。

如果只做应用层用户并发限制，不足以扛公网攻击。  
必须采用：

- **边缘层清洗**
- **代理层削峰**
- **应用层鉴权前限流 + 用户并发 + 成本分级**
- **监控与攻击模式联动**

这四层一起上，方案才完整。

---

## 13. 官方参考依据

以下官方文档可作为本方案落地时的实现依据：

- Cloudflare Rate limiting rules  
  https://developers.cloudflare.com/waf/rate-limiting-rules/
- Cloudflare HTTP DDoS Attack Protection managed ruleset  
  https://developers.cloudflare.com/ddos-protection/managed-rulesets/http/
- Cloudflare rate limiting best practices  
  https://developers.cloudflare.com/waf/rate-limiting-rules/best-practices/
- NGINX `limit_req` 官方文档  
  https://nginx.org/en/docs/http/ngx_http_limit_req_module.html
- NGINX `limit_conn` 官方文档  
  https://nginx.org/en/docs/http/ngx_http_limit_conn_module.html
- Go `net/http` `Server` 官方文档（`ReadHeaderTimeout`、`IdleTimeout`、`MaxHeaderBytes`）  
  https://pkg.go.dev/net/http
- Gin `SetTrustedProxies()` 官方文档  
  https://gin-gonic.com/en/docs/server-config/trusted-proxies/
- Gin Security Best Practices  
  https://gin-gonic.com/en/docs/middleware/security-guide/
