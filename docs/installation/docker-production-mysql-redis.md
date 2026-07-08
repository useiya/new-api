# Docker run 生产部署 new-api（复用已有 MySQL / Redis）

本文适用于不使用 `docker-compose`、只通过 `docker run` 部署 `new-api` 应用容器的生产环境。MySQL 和 Redis 已经作为 Docker 容器运行，应用容器通过 Docker 内部网络访问 MySQL / Redis，由宿主机上的 Nginx、Caddy 或其他网关提供 HTTPS 反向代理。

## 1. 部署架构

```text
公网
  ↓
HTTPS 反向代理（Nginx / Caddy / 宝塔等）
  ↓
new-api 容器：内部监听 3000（可运行多个实例）
  ↓
MySQL 容器
Redis 容器
```

生产环境建议：

- `new-api` 端口只绑定到宿主机 `127.0.0.1`，不要直接暴露到公网。
- MySQL / Redis 不对公网开放端口。
- `new-api`、MySQL、Redis 加入同一个 Docker network。
- 使用独立 `.env.production` 管理生产配置。
- 使用 Redis 时必须设置 `CRYPTO_SECRET`，多节点或后续扩容时必须固定 `SESSION_SECRET`。

## 2. 前置假设

本文示例假设已有容器名称如下：

- MySQL 容器名：`mysql`
- Redis 容器名：`redis`
- 单实例应用容器名：`new-api`
- 多实例应用容器名示例：`new-api-1`、`new-api-2`
- Docker 网络名：`1panel-network`
- 应用访问域名：`https://your-domain.com`

如果你的容器名不同，请把示例中的 `mysql`、`redis` 替换为实际容器名或网络别名。

## 3. 创建并连接 Docker 网络

确认 1Panel 网络已存在：

```bash
docker network inspect 1panel-network >/dev/null
```

把已有 MySQL 和 Redis 容器接入该网络（如果已经在该网络中，命令会提示已存在，可忽略）：

```bash
docker network connect 1panel-network mysql 2>/dev/null || true
docker network connect 1panel-network redis 2>/dev/null || true
```

检查网络：

```bash
docker inspect mysql --format '{{range $name, $_ := .NetworkSettings.Networks}}{{println $name}}{{end}}'
docker inspect redis --format '{{range $name, $_ := .NetworkSettings.Networks}}{{println $name}}{{end}}'
```

> 注意：应用容器内的 `localhost` 指向应用容器自己，不是宿主机，也不是 MySQL / Redis 容器。`SQL_DSN` 应使用 `mysql:3306`，`REDIS_CONN_STRING` 应使用 `redis:6379`。

## 4. 初始化 MySQL 数据库

进入 MySQL 容器：

```bash
docker exec -it mysql mysql -uroot -p
```

创建生产数据库和专用用户：

```sql
CREATE DATABASE IF NOT EXISTS `newapi`
  DEFAULT CHARACTER SET utf8mb4
  COLLATE utf8mb4_unicode_ci;

CREATE USER IF NOT EXISTS 'newapi'@'%' IDENTIFIED BY '请替换为强密码';
GRANT ALL PRIVILEGES ON `newapi`.* TO 'newapi'@'%';
FLUSH PRIVILEGES;
```

MySQL 时区检查示例：

```bash
docker exec -it mysql mysql -uroot -p -e "SELECT @@global.time_zone, @@session.time_zone, NOW();"
```

如果 MySQL 容器已经使用中国时区，`NOW()` 应显示当前北京时间。应用侧 `SQL_DSN` 中的 `loc=Asia%2FShanghai` 用于让 Go MySQL 驱动按中国时区解析 `datetime` / `timestamp` 值。

Redis 可用性检查示例：

```bash
docker exec -it redis redis-cli -a 'Redis强密码' ping
```

返回 `PONG` 表示 Redis 可用。

## 5. 准备目录

建议部署目录：

```text
/opt/app/new-api/
├── .env.production
├── data/
└── logs/
```

创建目录并设置权限：

```bash
mkdir -p /opt/app/new-api/data /opt/app/new-api/logs
cd /opt/app/new-api
sudo chown -R 1000:1000 data logs
```

官方 Dockerfile 中应用运行用户 UID/GID 为 `1000:1000`，因此挂载目录建议授予该用户写入权限。

## 6. 生产环境变量

创建 `/opt/app/new-api/.env.production`：

```env
ENVIRONMENT=production
GIN_MODE=release
DEBUG=false
TZ=Asia/Shanghai

SESSION_SECRET=请替换为openssl生成的随机字符串
CRYPTO_SECRET=请替换为另一个openssl生成的随机字符串


SQL_DSN=newapi:请替换为MySQL强密码@tcp(mysql:3306)/newapi?charset=utf8mb4&parseTime=True&loc=Asia%2FShanghai
REDIS_CONN_STRING=redis://:请替换为Redis强密码@redis:6379/0

ERROR_LOG_ENABLED=true
BATCH_UPDATE_ENABLED=true
SYNC_FREQUENCY=60
NODE_TYPE=master
NODE_NAME=new-api-node-1

TLS_INSECURE_SKIP_VERIFY=false
ENABLE_PPROF=false
TRUSTED_PROXIES=127.0.0.1,::1,172.16.0.0/12

GLOBAL_API_RATE_LIMIT_ENABLE=true
GLOBAL_API_RATE_LIMIT=1200
GLOBAL_API_RATE_LIMIT_DURATION=180
GLOBAL_WEB_RATE_LIMIT_ENABLE=true
GLOBAL_WEB_RATE_LIMIT=600
GLOBAL_WEB_RATE_LIMIT_DURATION=180
CRITICAL_RATE_LIMIT_ENABLE=true
CRITICAL_RATE_LIMIT=60
CRITICAL_RATE_LIMIT_DURATION=1200
LOGIN_RATE_LIMIT=20
LOGIN_RATE_LIMIT_DURATION=600
REGISTER_RATE_LIMIT=10
REGISTER_RATE_LIMIT_DURATION=3600
PASSWORD_RESET_RATE_LIMIT=5
PASSWORD_RESET_RATE_LIMIT_DURATION=3600
SEARCH_RATE_LIMIT=60
SEARCH_RATE_LIMIT_DURATION=60

RELAY_RATE_LIMIT_ENABLE=true
RELAY_PREAUTH_RATE_LIMIT_NUM=600
RELAY_TEXT_RATE_LIMIT_NUM=300
RELAY_IMAGE_RATE_LIMIT_NUM=60
RELAY_AUDIO_RATE_LIMIT_NUM=60
RELAY_REALTIME_RATE_LIMIT_NUM=30
RELAY_TASK_RATE_LIMIT_NUM=60
RELAY_TEXT_BODY_LIMIT_MB=32
RELAY_EMBEDDING_BODY_LIMIT_MB=16
RELAY_IMAGE_BODY_LIMIT_MB=64
RELAY_AUDIO_BODY_LIMIT_MB=128
RELAY_REALTIME_BODY_LIMIT_MB=16
RELAY_TASK_BODY_LIMIT_MB=64
RELAY_REALTIME_ACTIVE_CONN_LIMIT=10
RELAY_STREAM_ACTIVE_CONN_LIMIT=50

SECURITY_HEADERS_ENABLE=true
SECURITY_CSP_ENABLE=true
SECURITY_X_FRAME_OPTIONS=DENY
SECURITY_CSP_CONNECT_SRC='self' https: wss:
SECURITY_CSP_FRAME_ANCESTORS='none'

STREAMING_TIMEOUT=300
MAX_REQUEST_BODY_MB=32
STREAM_SCANNER_MAX_BUFFER_MB=64
MAX_FILE_DOWNLOAD_MB=32
ANONYMOUS_REQUEST_BODY_LIMIT_KB=256
```

`TRUSTED_PROXIES` 必须填写后端直接看到的可信反代 IP 或网段，否则登录限流、GeoIP、审计日志会记录 Docker 网关地址（例如 `172.18.0.1`）而不是真实用户 IP。Docker 网桥地址不固定时可使用 `172.16.0.0/12`，但不要把后端端口直接暴露给公网后再信任整个公网来源。限流建议保持开启，但按实际业务量调整阈值；不要用关闭限流来掩盖真实 IP 配置错误。

生成密钥：

```bash
openssl rand -base64 48
openssl rand -base64 48
```

分别填入 `SESSION_SECRET` 和 `CRYPTO_SECRET`。两个值不要相同，也不要提交到 Git 仓库。

## 7. 拉取镜像

本文不使用 `docker-compose`，只使用 Docker 原生命令部署。应用镜像使用：

```bash
ghcr.io/useiya/new-api:latest
```

拉取镜像：

```bash
docker pull ghcr.io/useiya/new-api:latest
```

## 8. 使用 docker run 启动单实例

先确认部署目录存在：

```bash
mkdir -p /opt/app/new-api/data /opt/app/new-api/logs
sudo chown -R 1000:1000 /opt/app/new-api/data /opt/app/new-api/logs
```

启动前如果已有旧容器，先停止并删除旧应用容器：

```bash
docker rm -f new-api 2>/dev/null || true
```

启动单实例：

```bash
docker run -d \
  --name new-api \
  --restart unless-stopped \
  --network 1panel-network \
  --env-file /opt/app/new-api/.env.production \
  -p 127.0.0.1:3000:3000 \
  -v /opt/app/new-api/data:/data \
  -v /opt/app/new-api/logs:/app/logs \
  --init \
  --security-opt no-new-privileges:true \
  --cap-drop ALL \
  ghcr.io/useiya/new-api:latest \
  --log-dir /app/logs
```

说明：

- `--network 1panel-network`：让应用通过 `mysql:3306`、`redis:6379` 访问已有容器。
- `-p 127.0.0.1:3000:3000`：只允许宿主机本地访问应用端口，由反向代理对公网提供 HTTPS。
- `--env-file /opt/app/new-api/.env.production`：加载生产环境变量。
- `-v /opt/app/new-api/data:/data`：持久化应用数据。
- `-v /opt/app/new-api/logs:/app/logs`：持久化日志。
- `--cap-drop ALL` 和 `no-new-privileges`：降低容器运行权限。

## 9. 验证运行状态

查看容器状态：

```bash
docker ps --filter name=new-api
```

查看日志：

```bash
docker logs -f new-api
```

检查健康状态：

```bash
curl http://127.0.0.1:3000/api/status
```

如果返回成功状态，说明应用已经能正常启动。

## 10. 多实例部署（可选）

`new-api` 支持多实例部署。多实例时所有应用容器共享同一个 MySQL、Redis、`SESSION_SECRET` 和 `CRYPTO_SECRET`，但每个实例应使用不同的容器名、宿主机端口、数据目录、日志目录和 `NODE_NAME`。

### 10.1 多实例目录

```bash
mkdir -p /opt/app/new-api/data/node-1 /opt/app/new-api/data/node-2 \
  /opt/app/new-api/logs/node-1 /opt/app/new-api/logs/node-2
sudo chown -R 1000:1000 /opt/app/new-api/data /opt/app/new-api/logs
```

### 10.2 启动两个实例

首次接入旧数据库或升级包含数据库结构变更的版本时，必须先启动 `NODE_TYPE=master` 实例并等待迁移完成，再启动 `NODE_TYPE=slave` 实例。否则 slave 不执行迁移，可能出现类似 `Unknown column 'users.group_id'` 或 `Unknown column 'channels.retry_times'` 的错误。

先删除旧实例容器：

```bash
docker rm -f new-api-1 new-api-2 2>/dev/null || true
```

启动第一个实例（master，会执行数据库迁移）：

```bash
docker run -d \
  --name new-api-1 \
  --restart unless-stopped \
  --network 1panel-network \
  --env-file /opt/app/new-api/.env.production \
  -e NODE_TYPE=master \
  -e NODE_NAME=new-api-node-1 \
  -p 127.0.0.1:3001:3000 \
  -v /opt/app/new-api/data/node-1:/data \
  -v /opt/app/new-api/logs/node-1:/app/logs \
  --init \
  --security-opt no-new-privileges:true \
  --cap-drop ALL \
  ghcr.io/useiya/new-api:latest \
  --log-dir /app/logs
```

确认 master 日志中没有数据库迁移错误，再启动第二个实例：

```bash
docker logs --tail=100 new-api-1
```

启动第二个实例（slave，不执行数据库迁移）：

```bash
docker run -d \
  --name new-api-2 \
  --restart unless-stopped \
  --network 1panel-network \
  --env-file /opt/app/new-api/.env.production \
  -e NODE_TYPE=slave \
  -e NODE_NAME=new-api-node-2 \
  -p 127.0.0.1:3002:3000 \
  -v /opt/app/new-api/data/node-2:/data \
  -v /opt/app/new-api/logs/node-2:/app/logs \
  --init \
  --security-opt no-new-privileges:true \
  --cap-drop ALL \
  ghcr.io/useiya/new-api:latest \
  --log-dir /app/logs
```

### 10.3 多实例验证

```bash
docker ps --filter name=new-api
curl http://127.0.0.1:3001/api/status
curl http://127.0.0.1:3002/api/status
```

### 10.4 多实例 Nginx upstream 示例

```nginx
upstream new_api_backend {
    server 127.0.0.1:3001 max_fails=3 fail_timeout=30s;
    server 127.0.0.1:3002 max_fails=3 fail_timeout=30s;
}

server {
    listen 80;
    server_name your-domain.com;

    location / {
        proxy_pass http://new_api_backend;

        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;

        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";

        proxy_buffering off;
        proxy_read_timeout 3600s;
        proxy_send_timeout 3600s;
    }
}
```

### 10.5 多实例注意事项

- 所有实例必须使用相同的 `SQL_DSN`、`REDIS_CONN_STRING`、`SESSION_SECRET`、`CRYPTO_SECRET`。
- 只能有一个实例设置 `NODE_TYPE=master`；其他实例设置 `NODE_TYPE=slave`。不设置 `NODE_TYPE` 时默认按 master 运行。
- 每个实例必须设置不同的 `NODE_NAME`，方便审计日志和系统实例页识别节点。
- 如果多个实例共用同一个 `.env.production`，建议把 `NODE_TYPE` 和 `NODE_NAME` 作为 `docker run -e` 参数逐个实例覆盖，避免所有实例拿到同一个节点身份。
- `BATCH_UPDATE_ENABLED=true` 可用于多实例，但每个实例会在本进程内短暂攒批后写入数据库；如果更重视计费/额度的崩溃一致性，可改为 `BATCH_UPDATE_ENABLED=false`。
- 每个实例使用不同宿主机端口，例如 `3001`、`3002`。
- 每个实例使用独立 `/data` 和 `/app/logs` 挂载目录，避免文件写入互相覆盖。
- 反向代理负责把公网流量分发到多个本地端口。

## 11. 单实例 Nginx 反向代理示例

```nginx
server {
    listen 80;
    server_name your-domain.com;

    location / {
        proxy_pass http://127.0.0.1:3000;

        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;

        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";

        proxy_buffering off;
        proxy_read_timeout 3600s;
        proxy_send_timeout 3600s;
    }
}
```

生产环境应继续配置 HTTPS，例如使用 Certbot：

```bash
certbot --nginx -d your-domain.com
```

## 12. 常见问题

### 12.1 应用连接不上 MySQL / Redis

先检查应用、MySQL、Redis 是否在同一个 Docker 网络：

```bash
docker inspect new-api --format '{{range $name, $_ := .NetworkSettings.Networks}}{{println $name}}{{end}}'
docker inspect mysql --format '{{range $name, $_ := .NetworkSettings.Networks}}{{println $name}}{{end}}'
docker inspect redis --format '{{range $name, $_ := .NetworkSettings.Networks}}{{println $name}}{{end}}'
```

再确认环境变量不要使用 `localhost`：

```env
# 错误：localhost 指向应用容器自己
SQL_DSN=newapi:password@tcp(localhost:3306)/newapi
REDIS_CONN_STRING=redis://:password@localhost:6379/0

# 正确：使用容器名或网络别名
SQL_DSN=newapi:password@tcp(mysql:3306)/newapi?charset=utf8mb4&parseTime=True&loc=Asia%2FShanghai
REDIS_CONN_STRING=redis://:password@redis:6379/0
```

### 12.2 登录状态异常或多节点状态不一致

固定并保管好：

```env
SESSION_SECRET=固定随机字符串
CRYPTO_SECRET=固定随机字符串
```

不要每次重启生成新值。后续扩容多个 `new-api` 容器时，所有节点必须使用相同的 `SESSION_SECRET` 和 `CRYPTO_SECRET`。

### 12.3 挂载目录无权限

确认目录归属：

```bash
sudo chown -R 1000:1000 /opt/app/new-api/data /opt/app/new-api/logs
```

然后重启应用容器：

```bash
docker restart new-api
```

### 12.4 报错 Unknown column

如果出现下面这类错误，表示当前数据库还没有完成新版本 schema 迁移：

```text
Unknown column 'users.group_id'
Unknown column 'users.max_concurrent_requests'
Unknown column 'channels.retry_times'
```

多实例部署时常见原因是先启动了 `NODE_TYPE=slave` 节点，slave 不执行数据库迁移。

推荐恢复步骤：

1. 停止所有应用实例。
2. 只启动一个 `NODE_TYPE=master` 实例。
3. 查看 master 日志，确认迁移无错误。
4. 再启动其他 `NODE_TYPE=slave` 实例。

如果 master 也无法完成迁移，先备份数据库，再执行完整检查与补齐脚本：

```bash
mysql -h127.0.0.1 -P3306 -uroot -p new_api < docs/installation/mysql-schema-check-fix.sql
```

该脚本会检查并补齐 `users.group_id`、`users.max_concurrent_requests`、`channels.retry_times`、`channels.retry_delay_ms`、`channels.max_concurrent_requests`、系统任务表、系统实例表、权限表等新版本需要的表和字段。

## 13. 升级

升级前建议备份 MySQL 数据库和 `/opt/app/new-api/data`、`/opt/app/new-api/logs`。

单实例升级：

```bash
docker pull ghcr.io/useiya/new-api:latest
docker rm -f new-api
docker run -d \
  --name new-api \
  --restart unless-stopped \
  --network 1panel-network \
  --env-file /opt/app/new-api/.env.production \
  -p 127.0.0.1:3000:3000 \
  -v /opt/app/new-api/data:/data \
  -v /opt/app/new-api/logs:/app/logs \
  --init \
  --security-opt no-new-privileges:true \
  --cap-drop ALL \
  ghcr.io/useiya/new-api:latest \
  --log-dir /app/logs
```

多实例升级：

```bash
docker pull ghcr.io/useiya/new-api:latest
docker rm -f new-api-1 new-api-2

docker run -d \
  --name new-api-1 \
  --restart unless-stopped \
  --network 1panel-network \
  --env-file /opt/app/new-api/.env.production \
  -e NODE_TYPE=master \
  -e NODE_NAME=new-api-node-1 \
  -p 127.0.0.1:3001:3000 \
  -v /opt/app/new-api/data/node-1:/data \
  -v /opt/app/new-api/logs/node-1:/app/logs \
  --init \
  --security-opt no-new-privileges:true \
  --cap-drop ALL \
  ghcr.io/useiya/new-api:latest \
  --log-dir /app/logs

docker run -d \
  --name new-api-2 \
  --restart unless-stopped \
  --network 1panel-network \
  --env-file /opt/app/new-api/.env.production \
  -e NODE_TYPE=slave \
  -e NODE_NAME=new-api-node-2 \
  -p 127.0.0.1:3002:3000 \
  -v /opt/app/new-api/data/node-2:/data \
  -v /opt/app/new-api/logs/node-2:/app/logs \
  --init \
  --security-opt no-new-privileges:true \
  --cap-drop ALL \
  ghcr.io/useiya/new-api:latest \
  --log-dir /app/logs
```

升级后检查日志和健康状态：

```bash
docker logs --tail=100 new-api
curl http://127.0.0.1:3000/api/status

docker logs --tail=100 new-api-1
docker logs --tail=100 new-api-2
curl http://127.0.0.1:3001/api/status
curl http://127.0.0.1:3002/api/status
```
