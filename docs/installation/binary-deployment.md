# 二进制部署教程

本文档面向需要二次开发并自行打包的场景。项目最终可以部署为单个 `new-api` 二进制文件，前端静态资源会在编译时嵌入到 Go 程序中。

## 构建原理

项目启动入口是 `main.go`，其中通过 `go:embed` 嵌入两套前端构建产物：

- `web/default/dist`
- `web/classic/dist`

因此，干净环境下不能直接执行 `go build`。必须先构建两套前端，生成对应的 `dist` 目录，再编译后端二进制。

服务默认监听 `3000` 端口，也可以通过 `PORT` 环境变量或 `--port` 参数覆盖。

## 环境要求

- Go 1.22 或更高版本
- Bun
- Linux 服务器
- 可选：MySQL、PostgreSQL、Redis

生产环境推荐使用 MySQL 或 PostgreSQL。未设置 `SQL_DSN` 时，程序会默认使用 SQLite。

## 本机构建

在项目根目录执行：

```bash
cd /path/to/new-api
```

构建默认前端：

```bash
cd web/default
bun install
DISABLE_ESLINT_PLUGIN=true VITE_REACT_APP_VERSION=$(cat ../../VERSION) bun run build
```

构建 classic 前端：

```bash
cd ../classic
bun install
VITE_REACT_APP_VERSION=$(cat ../../VERSION) bun run build
```

回到项目根目录编译后端：

```bash
cd ../..
go mod download
go build -o new-api
```

如果需要减小二进制体积并写入版本号，可以使用：

```bash
go build \
  -ldflags "-s -w -X 'github.com/QuantumNous/new-api/common.Version=$(cat VERSION)'" \
  -o new-api
```

其中：

- `-s -w`：去掉符号表和调试信息，减小体积。
- `-X ...common.Version=...`：把 `VERSION` 文件中的版本号写入程序。

二次开发调试阶段可以不加 `-ldflags`。

## 交叉编译 Linux 二进制

如果在 macOS 或其他平台上构建 Linux 服务器二进制，可以指定 `GOOS` 和 `GOARCH`。

Linux x86_64：

```bash
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o new-api-linux-amd64
```

Linux ARM64：

```bash
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o new-api-linux-arm64
```

正式发版示例：

```bash
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build \
  -ldflags "-s -w -X 'github.com/QuantumNous/new-api/common.Version=$(cat VERSION)'" \
  -o new-api-linux-arm64
```

## 服务器目录

当前生产服务器推荐部署到 `/data/newapi`：

```text
/data/newapi/
  new-api
  .env
  data/
  logs/
```

上传二进制后赋予执行权限：

```bash
sudo mkdir -p /data/newapi/data /data/newapi/logs
sudo chown -R ezaiUser:ezaiUser /data/newapi
sudo chmod +x /data/newapi/new-api
```

## 环境变量配置

程序启动时会自动读取工作目录下的 `.env` 文件，也可以通过 systemd `EnvironmentFile` 注入。

示例 `.env`：

```env
PORT=26041
TZ=Asia/Shanghai
GIN_MODE=release

# 推荐生产使用 MySQL 或 PostgreSQL
SQL_DSN=root:password@tcp(127.0.0.1:3306)/new-api?parseTime=true
# SQL_DSN=postgresql://user:password@127.0.0.1:5432/new-api

# 可选，推荐生产启用 Redis
REDIS_CONN_STRING=redis://:password@127.0.0.1:6379/0

# 生产必须替换为足够长的随机字符串
SESSION_SECRET=replace-with-a-random-session-secret
CRYPTO_SECRET=replace-with-a-random-crypto-secret

ERROR_LOG_ENABLED=true
BATCH_UPDATE_ENABLED=true
NODE_NAME=new-api-node-1
```

如果使用 SQLite，可以不设置 `SQL_DSN`，并显式指定数据库路径：

```env
SQLITE_PATH=/data/newapi/data/new-api.db
```

多机部署时必须保证所有节点使用相同的 `SESSION_SECRET`。如果多个节点共用 Redis，也必须保证 `CRYPTO_SECRET` 一致。

## 手动启动

```bash
cd /data/newapi
./new-api --port 26041 --log-dir ./logs
```

启动后访问：

```text
http://服务器IP:26041
```

首次初始化时，如果数据库中没有用户，程序会创建默认 root 用户：

```text
username: root
password: 123456
```

上线后请立即修改默认密码。

## systemd 部署

创建服务文件：

```bash
sudo nano /etc/systemd/system/newapi.service
```

写入：

```ini
[Unit]
Description=new-api - AI API Gateway Platform
After=network-online.target postgresql.service redis.service
Wants=network-online.target postgresql.service redis.service

[Service]
Type=simple
User=ezaiUser
Group=ezaiUser

WorkingDirectory=/data/newapi
EnvironmentFile=-/data/newapi/.env
Environment=GIN_MODE=release
Environment=PORT=26041
Environment=TZ=Asia/Shanghai

ExecStart=/data/newapi/new-api --port 26041 --log-dir /data/newapi/logs

Restart=always
RestartSec=5
StartLimitIntervalSec=60
StartLimitBurst=10

StandardOutput=journal
StandardError=journal
SyslogIdentifier=newapi

LimitNOFILE=65535

NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=full
ProtectHome=true
ReadWritePaths=/data/newapi

[Install]
WantedBy=multi-user.target
```

启用并启动：

```bash
sudo systemctl daemon-reload
sudo systemctl enable newapi
sudo systemctl start newapi
```

查看状态：

```bash
sudo systemctl status newapi
```

查看日志：

```bash
journalctl -u newapi -f
```

## 反向代理建议

生产环境建议在前面放置 Nginx、Caddy 或其他网关，并配置 HTTPS。

Nginx 示例：

```nginx
server {
    listen 80;
    server_name example.com;

    client_max_body_size 128m;

    location / {
        proxy_pass http://127.0.0.1:3000;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;

        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_buffering off;
    }
}
```

流式响应场景建议关闭代理缓冲，避免 SSE 输出被延迟。

## 二次开发发布流程

只修改后端代码：

```bash
go build -o new-api
```

修改了前端代码：

```bash
cd web/default
DISABLE_ESLINT_PLUGIN=true VITE_REACT_APP_VERSION=$(cat ../../VERSION) bun run build

cd ../classic
VITE_REACT_APP_VERSION=$(cat ../../VERSION) bun run build

cd ../..
go build -o new-api
```

修改了版本号或准备正式发版：

```bash
go build \
  -ldflags "-s -w -X 'github.com/QuantumNous/new-api/common.Version=$(cat VERSION)'" \
  -o new-api
```

上传新二进制后重启服务：

```bash
sudo systemctl restart newapi
```

## 常见问题

### go build 报错找不到 web/default/dist

原因是前端还没有构建。先执行：

```bash
cd web/default && bun run build
cd ../classic && bun run build
```

再回到项目根目录执行 `go build`。

### 版本号显示为 v0.0.0

这是因为编译时没有使用 `-ldflags -X` 写入 `common.Version`。不影响核心运行，如需正确显示版本号，请使用正式发版编译命令。

### 多节点登录状态不一致

检查所有节点是否使用相同的 `SESSION_SECRET`。如果使用 Redis，还需要保持 `CRYPTO_SECRET` 一致。

### SQLite 数据丢失

确认 `SQLITE_PATH` 指向持久化目录，或者确认程序工作目录下的数据目录没有被清理。生产环境更推荐使用 MySQL 或 PostgreSQL。
