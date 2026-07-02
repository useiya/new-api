# DDoS 系统层部署加固方案

> 适用范围：公网部署的 new-api，尤其是暴露 `/v1`、`/v1beta`、`/mj`、`/suno` 等 Relay 接口的生产环境。  
> 配套文件：
> - [`nginx-ddos-hardening.example.conf`](./nginx-ddos-hardening.example.conf)
> - [`prometheus-ddos-alerts.example.yml`](./prometheus-ddos-alerts.example.yml)

---

## 1. 结论

应用内防护已经覆盖 HTTP flood、鉴权前限流、高成本接口限流、请求体分级、压缩放大、Realtime/Streaming 活跃连接和 Attack Mode。

但生产级 DDoS 防护不能只依赖 Go 应用。完整链路应是：

```text
CDN / WAF / 高防
        ↓
Nginx / Ingress / API Gateway
        ↓
服务器防火墙 / 安全组
        ↓
new-api 应用层防护
        ↓
Redis / DB / 上游模型服务
```

系统层的目标是：

1. 大流量不要直接打到源站。
2. TCP/连接层攻击不要打到 Go 进程。
3. 明显异常请求在 Nginx/Ingress 就被削峰。
4. Redis/DB/metrics/管理端口不暴露公网。
5. 攻击发生时可以快速开启应用内 `Relay Attack Mode` 并联动告警。

---

## 2. 必做项清单

### 2.1 源站隐藏

生产环境应满足：

- 源站公网 IP 不直接暴露给用户。
- 用户只访问 CDN / WAF / 高防入口。
- 源站安全组只允许 CDN/WAF 回源 IP、Nginx/Ingress 内网 IP 访问应用端口。
- Go 服务监听内网或 localhost，例如：

```env
PORT=3000
```

Nginx 与 Go 服务在同机时，建议 Go 只被本机反代访问：

```text
公网用户 -> CDN/WAF -> Nginx:443 -> 127.0.0.1:3000
```

### 2.2 Redis 生产强依赖

公网 Relay 生产环境建议强制 Redis：

```env
REDIS_CONN_STRING=redis://:password@redis.internal:6379/0
REQUIRE_REDIS_FOR_PUBLIC_RELAY=true
```

原因：

- 多实例部署时，本地内存限流无法跨节点共享。
- Relay 鉴权前限流、并发计数、会话等能力需要集中状态。

### 2.3 Trusted Proxies

应用内真实 IP 判断依赖 Gin Trusted Proxies。部署在 CDN/Nginx 后必须配置：

```env
TRUSTED_PROXIES=127.0.0.1,10.0.0.0/8,172.16.0.0/12,192.168.0.0/16
```

如果源站前面是 Cloudflare、阿里云 CDN、腾讯云 EdgeOne 等，应把可信回源代理网段加入 `TRUSTED_PROXIES`，并在 Nginx 中正确设置：

```nginx
proxy_set_header X-Real-IP       $realip_remote_addr;
proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
```

不要在应用代码里直接信任用户伪造的 `X-Forwarded-For`。

### 2.4 HTTP Server 超时

应用已支持以下环境变量，生产建议显式配置：

```env
HTTP_READ_HEADER_TIMEOUT_SECONDS=5
HTTP_READ_TIMEOUT_SECONDS=30
HTTP_IDLE_TIMEOUT_SECONDS=60
HTTP_MAX_HEADER_BYTES=1048576
```

说明：

- `ReadHeaderTimeout` 抗慢 header。
- `ReadTimeout` 抗慢 body。
- `IdleTimeout` 控制空闲连接占用。
- 不建议随意设置较短 `WriteTimeout`，因为 Relay 存在 streaming/realtime。

### 2.5 Nginx / Ingress 限流

建议在反向代理层配置：

- `limit_req`：按 IP 限制请求速率。
- `limit_conn`：按 IP 限制连接数。
- `client_max_body_size`：限制最大请求体。
- `client_body_timeout`：限制慢 body。
- `client_header_timeout`：限制慢 header。
- Realtime/Streaming 单独 location，避免普通短请求 timeout 影响长连接。

参考：[`nginx-ddos-hardening.example.conf`](./nginx-ddos-hardening.example.conf)

### 2.6 防火墙 / 安全组

建议安全组规则：

| 资源 | 公网访问 | 建议 |
| --- | --- | --- |
| CDN/WAF 入口 | 是 | 只开放 80/443 |
| Nginx/Ingress | 视部署而定 | 若在源站，尽量只允许 CDN 回源 IP |
| Go 应用端口 | 否 | 只允许本机/内网 Nginx 访问 |
| Redis | 否 | 只允许应用内网访问 |
| MySQL/PostgreSQL | 否 | 只允许应用内网访问 |
| `/metrics` | 否 | 只允许 Prometheus 或内网访问 |
| SSH | 否/白名单 | 只允许运维固定 IP |

### 2.7 监控告警

应用已暴露 Prometheus 指标：

- `http_requests_total`
- `http_request_duration_seconds`
- `http_request_size_bytes`
- `http_response_size_bytes`
- `http_requests_in_flight`
- `rate_limit_rejects_total`

参考告警规则：[`prometheus-ddos-alerts.example.yml`](./prometheus-ddos-alerts.example.yml)

---

## 3. 推荐上线基线

### 3.1 应用环境变量

```env
# Redis
REDIS_CONN_STRING=redis://:password@redis.internal:6379/0
REQUIRE_REDIS_FOR_PUBLIC_RELAY=true

# Trusted proxies，根据实际 CDN/Nginx/Ingress 网段调整
TRUSTED_PROXIES=127.0.0.1,10.0.0.0/8,172.16.0.0/12,192.168.0.0/16

# HTTP server timeout
HTTP_READ_HEADER_TIMEOUT_SECONDS=5
HTTP_READ_TIMEOUT_SECONDS=30
HTTP_IDLE_TIMEOUT_SECONDS=60
HTTP_MAX_HEADER_BYTES=1048576

# Relay 防护默认开启
RELAY_RATE_LIMIT_ENABLE=true
RELAY_REQUEST_BODY_LIMIT_ENABLE=true
COMPRESSED_REQUEST_GUARD_ENABLE=true
RELAY_ACTIVE_CONNECTION_LIMIT_ENABLE=true

# Attack Mode 默认关闭，由管理员页面按需开启
RELAY_ATTACK_MODE_ENABLE=false
```

### 3.2 管理员页面基线

页面位置：

```text
System Settings -> Operations -> Relay Security
```

建议：

- `Enable relay rate limiting`：开启。
- `Enable relay request body limits`：开启。
- `Enable compressed request guard`：开启。
- `Enable relay active connection limits`：开启。
- `Enable relay attack mode`：默认关闭，攻击时开启。
- `Disable model listing in attack mode`：建议开启，用于攻击时减少无意义请求。

---

## 4. Attack Mode 操作手册

### 4.1 什么时候开启

出现任一情况可开启：

- `/v1`、`/v1beta`、`/mj`、`/suno` 请求量异常升高。
- `rate_limit_rejects_total` 快速增长。
- 429 比例持续升高且伴随 CPU/Redis 压力上升。
- Realtime/Streaming 活跃连接数异常升高。
- 上游模型错误率/超时率明显升高。

### 4.2 开启后观察

重点观察：

- 业务成功率是否恢复。
- 429 是否集中在恶意 IP/异常路由。
- CPU/内存/Redis 延迟是否下降。
- 上游模型错误率是否下降。
- 正常用户投诉是否增加。

### 4.3 什么时候关闭

满足以下条件 10-30 分钟后可关闭：

- 请求量回落到正常区间。
- 429 峰值消退。
- CPU/内存/Redis 延迟恢复。
- 上游错误率恢复。
- CDN/WAF/Nginx 已经拦住主要攻击流量。

---

## 5. 分层防护建议值

| 层级 | 防护点 | 建议 |
| --- | --- | --- |
| CDN/WAF | L3/L4 大流量 | 开启云厂商 DDoS 防护/高防 |
| CDN/WAF | HTTP flood | 按路径配置速率限制和 Bot Challenge |
| Nginx | 普通 API | `limit_req` 10-30 r/s/IP，按实际用户规模调整 |
| Nginx | Relay | `/v1`、`/v1beta` 单独限流 |
| Nginx | Realtime | 单 IP 连接数限制，timeout 单独放宽 |
| 应用 | 鉴权前 | Relay IP 限流 |
| 应用 | 已鉴权 | 用户级并发限制、模型请求限流 |
| 应用 | 攻击中 | Attack Mode |
| Redis | 状态共享 | 生产必须启用 |
| 监控 | 告警 | Prometheus + Alertmanager |

---

## 6. 验收清单

上线前检查：

- [ ] 源站 IP 未直接暴露，或安全组只允许 CDN/WAF 回源。
- [ ] Go 应用端口不直接暴露公网。
- [ ] Redis/DB 不暴露公网。
- [ ] `TRUSTED_PROXIES` 已按实际代理链配置。
- [ ] `REQUIRE_REDIS_FOR_PUBLIC_RELAY=true` 已开启。
- [ ] Nginx/Ingress 已配置 `limit_req`、`limit_conn`、body/header timeout。
- [ ] `/metrics` 只允许 Prometheus/内网访问。
- [ ] Prometheus 告警规则已加载。
- [ ] 管理员页面 `Relay Security` 默认防护已开启。
- [ ] 已进行无效 token flood、压缩炸弹、Realtime 连接占满、正常请求回归测试。

---

## 7. 注意事项

1. 不要把所有限流阈值设得过低，否则会误伤正常高并发用户。
2. Streaming/Reatime 不能套用普通短请求的超短 timeout。
3. 如果有多个应用实例，必须启用 Redis，否则应用内限流只在单实例内有效。
4. CDN/WAF 的真实 IP 头必须和 Nginx、`TRUSTED_PROXIES` 一致。
5. 大带宽、SYN flood、UDP flood 必须依赖云厂商/CDN/高防，应用层无法单独处理。
