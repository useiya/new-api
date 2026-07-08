# 1Panel + OpenResty 部署与优雅停机

本文档说明如何在 **1Panel 容器管理 + OpenResty 反向代理** 场景下部署 new-api，并确保在 1Panel 中点击 **停止** 时能够执行优雅停机。

## 目标

部署多实例时，发布其中一台节点需要满足：

- 拒绝新请求
- 正在处理的请求继续完成
- 处理完成后再退出进程

要实现这一点，需要同时满足：

1. 应用本身支持 `SIGTERM` 优雅退出
2. Docker 容器的停止宽限时间足够长

本仓库已经提供了应用侧优雅停机支持，1Panel 侧只需要正确配置容器启动参数并使用正确的停止操作。

---

## 推荐启动命令

### 节点 1（Master）

```bash
docker run -d \
  --name new-api-1 \
  --restart unless-stopped \
  --network 1panel-network \
  --env-file /opt/app/new-api/.env.production \
  -e NODE_TYPE=master \
  -e NODE_NAME=new-api-node-1 \
  -e GRACEFUL_SHUTDOWN_DRAIN_WAIT_SECONDS=8 \
  -e GRACEFUL_SHUTDOWN_TIMEOUT_SECONDS=60 \
  -p 127.0.0.1:26725:3000 \
  -v /opt/app/new-api/data/node-1:/data \
  -v /opt/app/new-api/logs/node-1:/app/logs \
  --init \
  --stop-signal SIGTERM \
  --stop-timeout 90 \
  --security-opt no-new-privileges:true \
  --cap-drop ALL \
  calciumion/new-api:latest \
  --log-dir /app/logs
```

### 节点 2（Slave）

```bash
docker run -d \
  --name new-api-2 \
  --restart unless-stopped \
  --network 1panel-network \
  --env-file /opt/app/new-api/.env.production \
  -e NODE_TYPE=slave \
  -e NODE_NAME=new-api-node-2 \
  -e GRACEFUL_SHUTDOWN_DRAIN_WAIT_SECONDS=8 \
  -e GRACEFUL_SHUTDOWN_TIMEOUT_SECONDS=60 \
  -p 127.0.0.1:26726:3000 \
  -v /opt/app/new-api/data/node-2:/data \
  -v /opt/app/new-api/logs/node-2:/app/logs \
  --init \
  --stop-signal SIGTERM \
  --stop-timeout 90 \
  --security-opt no-new-privileges:true \
  --cap-drop ALL \
  calciumion/new-api:latest \
  --log-dir /app/logs
```

> 多实例部署时，`SESSION_SECRET` 必须在所有节点上保持一致，建议统一写在 `.env.production` 中，不要每次启动时动态生成。

---

## 关键参数说明

### `--stop-timeout 90`

这是 1Panel 场景里最关键的 Docker 参数。

- 1Panel 容器管理中的 **停止** 本质上调用的是 Docker `stop`
- Docker 会先向容器发送 `SIGTERM`
- 等待 `stop-timeout` 指定的秒数
- 超时后才会发送 `SIGKILL`

如果不显式设置，Linux 下 Docker 默认等待时间通常只有 `10` 秒，长请求、SSE 或流式响应很容易还没结束就被强制终止。

当前推荐值：

- `GRACEFUL_SHUTDOWN_DRAIN_WAIT_SECONDS=8`
- `GRACEFUL_SHUTDOWN_TIMEOUT_SECONDS=60`
- `--stop-timeout 90`

也就是：

- 先给上游代理约 `8` 秒摘流
- 再给应用约 `60` 秒处理存量请求
- Docker 总共等待 `90` 秒，留出额外余量，避免应用还没走完优雅停机就被强制终止

### `--stop-signal SIGTERM`

显式指定停止信号，和应用侧优雅停机逻辑保持一致。

### `--init`

建议保留。它不是优雅停机的核心，但能帮助容器更稳地处理子进程和信号转发。

### `GRACEFUL_SHUTDOWN_DRAIN_WAIT_SECONDS=8`

应用收到 `SIGTERM` 后先进入 draining，等待一小段时间让上游代理完成摘流。

### `GRACEFUL_SHUTDOWN_TIMEOUT_SECONDS=60`

应用层等待正在处理请求完成的最长时间，应不大于 `--stop-timeout`。

如果你的部署场景里经常存在更长的流式请求，可以按需一起调大，例如：

- `GRACEFUL_SHUTDOWN_DRAIN_WAIT_SECONDS=8`
- `GRACEFUL_SHUTDOWN_TIMEOUT_SECONDS=120`
- `--stop-timeout 150`

---

## 1Panel 中应该点哪个按钮

### 可以用于优雅停机

- **停止**

点击 **停止** 时，容器会收到 `SIGTERM`，应用可以执行优雅停机。

### 不要用于优雅停机

- **暂停**
- **强制停止**

原因：

- **暂停** 会冻结容器进程，不会让请求自然处理完成
- **强制停止** 会直接杀进程，属于非优雅停机

---

## OpenResty 反向代理建议

如果是同机 OpenResty 反代，建议通过本机端口转发到容器：

- `127.0.0.1:26725 -> new-api-1:3000`
- `127.0.0.1:26726 -> new-api-2:3000`

OpenResty upstream 示例：

```nginx
upstream new_api_backend {
    least_conn;
    server 127.0.0.1:26725 max_fails=1 fail_timeout=10s;
    server 127.0.0.1:26726 max_fails=1 fail_timeout=10s;
    keepalive 64;
}
```

如果已经接入 `/api/health/ready` 主动健康检查，发布时可以依赖健康检查自动摘流；否则建议先手工从 upstream 摘掉节点，再在 1Panel 中点击 **停止**。

---

## 推荐发布流程

发布单个节点时建议按以下顺序操作：

1. 先让 OpenResty 不再向该节点分发新请求
2. 在 1Panel 容器管理中点击该节点的 **停止**
3. 等待容器优雅退出
4. 更新镜像并重新启动容器
5. 确认 `/api/health/ready` 恢复正常
6. 再把该节点加回 upstream

---

## 多实例注意事项

### 1. 只能有一台 Master

本项目中：

- `NODE_TYPE=master` 表示主节点
- `NODE_TYPE=slave` 表示从节点

建议：

- 仅一台实例使用 `NODE_TYPE=master`
- 其它实例统一使用 `NODE_TYPE=slave`

否则后台任务可能在多台机器上重复执行。

### 2. `SESSION_SECRET` 必须一致

多实例下所有节点必须使用同一个 `SESSION_SECRET`，否则登录态会不一致。

### 3. `NODE_NAME` 建议唯一且稳定

例如：

- `new-api-node-1`
- `new-api-node-2`

便于审计日志和实例管理识别节点身份。

### 4. CORS 配置按需启用

如果你的部署是：

- OpenResty 同域反代
- 浏览器只通过同一个域名访问
- 不需要跨域调用

那么可以**不配置** `CORS_ALLOW_ORIGINS`。

此时服务会默认：

- 不注入跨域响应头
- 保持同源访问可用

只有在你明确需要浏览器跨域访问时，才需要配置：

```env
CORS_ALLOW_ORIGINS=https://your-domain.com,https://admin.your-domain.com
```

---

## 验收检查

部署完成后建议至少确认：

- [ ] 容器启动命令包含 `--stop-timeout 90`
- [ ] 容器启动命令包含 `--stop-signal SIGTERM`
- [ ] 所有实例的 `SESSION_SECRET` 一致
- [ ] 只有一台实例是 `master`
- [ ] 1Panel 中发布时使用 **停止**，而不是 **暂停** / **强制停止**
- [ ] OpenResty 已具备摘流能力或有明确的手工摘流流程
