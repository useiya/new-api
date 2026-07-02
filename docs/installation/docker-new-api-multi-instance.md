# Docker 多实例部署 new-api（复用已有 MySQL / Redis）

本文只部署 `new-api` 应用容器，不创建 MySQL、Redis，也不涉及反向代理配置。适用于：MySQL 和 Redis 已经以 Docker 容器运行，多个 `new-api` 实例共享同一套 MySQL / Redis。

## 1. 部署目标

- MySQL：已有 Docker 容器，作为主数据库。
- Redis：已有 Docker 容器，作为多实例共享缓存、会话和并发控制基础设施。
- new-api：部署 1 个主节点 + N 个从节点。
- 对外端口：每个实例暴露独立宿主机端口，例如 `3001`、`3002`。
- 配置文件：使用自定义 env 文件，例如 `./config/new-api.prod.env`。

> 说明：应用容器内部默认监听 `3000`，多实例时只需要映射不同的宿主机端口，不建议修改容器内部端口。

## 2. 前置检查

### 2.1 确认 MySQL / Redis 容器名称

```bash
docker ps --format 'table {{.Names}}\t{{.Image}}\t{{.Ports}}'
```

假设结果中：

- MySQL 容器名：`mysql`
- Redis 容器名：`redis`

如果你的容器名不同，后续配置中的 `mysql`、`redis` 要替换为实际容器名或网络别名。

### 2.2 确认 Docker 网络

优先让 `new-api` 与 MySQL、Redis 加入同一个 Docker 网络，这样数据库端口不需要暴露到公网。

查看 MySQL 所在网络：

```bash
docker inspect mysql --format '{{range $name, $_ := .NetworkSettings.Networks}}{{println $name}}{{end}}'
```

查看 Redis 所在网络：

```bash
docker inspect redis --format '{{range $name, $_ := .NetworkSettings.Networks}}{{println $name}}{{end}}'
```

如果两者不在同一个网络，可以创建一个共享网络并把 MySQL、Redis 接入：

```bash
docker network create new-api-shared

docker network connect new-api-shared mysql
docker network connect new-api-shared redis
```

后续 `docker-compose.yml` 中使用这个外部网络：

```yaml
networks:
  new-api-shared:
    external: true
    name: new-api-shared
```

## 3. 准备 MySQL 数据库

进入 MySQL 容器：

```bash
docker exec -it mysql mysql -uroot -p
```

创建数据库和账号：

```sql
CREATE DATABASE IF NOT EXISTS `new-api`
  DEFAULT CHARACTER SET utf8mb4
  COLLATE utf8mb4_unicode_ci;

CREATE USER IF NOT EXISTS 'newapi'@'%' IDENTIFIED BY '请替换为强密码';
GRANT ALL PRIVILEGES ON `new-api`.* TO 'newapi'@'%';
FLUSH PRIVILEGES;
```

退出后可简单验证 Redis：

```bash
docker exec -it redis redis-cli -a 'Redis强密码' ping
```

返回 `PONG` 表示可用。

## 4. 目录结构

建议在服务器上使用如下目录：

```text
/opt/new-api/
├── Dockerfile
├── web/
├── common/
├── ...
├── docker-compose.yml
├── config/
│   └── new-api.prod.env
├── data/
│   ├── node-1/
│   └── node-2/
└── logs/
    ├── node-1/
    └── node-2/
```

如果使用本仓库源码构建镜像，`/opt/new-api` 应该是项目源码根目录，`docker-compose.yml` 也放在源码根目录。如果只使用已经构建好的镜像，可以不需要源码目录，见第 6 节中的镜像部署写法。

创建目录：

```bash
mkdir -p /opt/new-api/config \
  /opt/new-api/data/node-1 /opt/new-api/data/node-2 \
  /opt/new-api/logs/node-1 /opt/new-api/logs/node-2

cd /opt/new-api

# 镜像内应用用户 UID/GID 为 1000，挂载目录需要可写
sudo chown -R 1000:1000 /opt/new-api/data /opt/new-api/logs
```

## 5. 自定义配置文件

创建配置文件：

```bash
nano /opt/new-api/config/new-api.prod.env
```

示例内容：

```env
# 基础运行环境
ENVIRONMENT=production
GIN_MODE=release
TZ=Asia/Shanghai

# 多实例必须固定且所有节点完全一致；请使用强随机值，不要使用示例值
SESSION_SECRET=请使用_openssl_rand_base64_48_生成的强随机字符串_1
CRYPTO_SECRET=请使用_openssl_rand_base64_48_生成的强随机字符串_2

# MySQL：mysql 是 Docker 网络内的 MySQL 容器名或网络别名
SQL_DSN=newapi:请替换为强密码@tcp(mysql:3306)/new-api?charset=utf8mb4&parseTime=true&loc=Local

# Redis：redis 是 Docker 网络内的 Redis 容器名或网络别名
REDIS_CONN_STRING=redis://:Redis强密码@redis:6379/0

# 日志与批量更新
ERROR_LOG_ENABLED=true
BATCH_UPDATE_ENABLED=true

# 建议多实例下收敛连接池，避免每个实例默认占用过多 MySQL 连接
SQL_MAX_IDLE_CONNS=10
SQL_MAX_OPEN_CONNS=50
SQL_MAX_LIFETIME=60
REDIS_POOL_SIZE=10

# 可选：首次初始化时指定 root 初始密码；不设置则会在日志中自动生成
# INITIAL_ROOT_PASSWORD=请替换为强密码
```

生成密钥示例：

```bash
openssl rand -base64 48
openssl rand -base64 48
```

> 重要：`SESSION_SECRET` 和 `CRYPTO_SECRET` 在所有实例中必须一致，且后续升级/重启也不要变更，否则会导致登录态、加密数据或 Redis 中的数据不可用。
>
> 建议 MySQL / Redis 密码避免直接包含 `@`、`:`、`/`、`?`、`#`、`&` 等连接字符串分隔字符，避免 DSN 解析歧义。

## 6. docker-compose.yml

下面示例部署两个实例：

- `new-api-1`：主节点，宿主机端口 `3001`。
- `new-api-2`：从节点，宿主机端口 `3002`。

```yaml
x-new-api-common: &new-api-common
  build:
    context: .
    dockerfile: Dockerfile
  image: new-api:local
  restart: always
  command: --log-dir /app/logs
  env_file:
    - ./config/new-api.prod.env
  networks:
    - new-api-shared
  healthcheck:
    test: ["CMD-SHELL", "wget -q -O - http://localhost:3000/api/status | grep -o '\"success\":\\s*true' || exit 1"]
    interval: 30s
    timeout: 10s
    retries: 3

services:
  new-api-1:
    <<: *new-api-common
    container_name: new-api-1
    environment:
      NODE_NAME: new-api-node-1
      NODE_TYPE: master
    ports:
      - "3001:3000"
    volumes:
      - ./data/node-1:/data
      - ./logs/node-1:/app/logs

  new-api-2:
    <<: *new-api-common
    container_name: new-api-2
    environment:
      NODE_NAME: new-api-node-2
      NODE_TYPE: slave
    ports:
      - "3002:3000"
    volumes:
      - ./data/node-2:/data
      - ./logs/node-2:/app/logs

networks:
  new-api-shared:
    external: true
    name: new-api-shared
```

如果你的源码不在 `/opt/new-api`，请把 `build.context` 指向源码目录，或者在源码根目录执行部署命令。

如果你使用已经构建好的镜像，不在服务器上构建源码，可以把上面的 `build` 删除，只保留：

```yaml
image: new-api:local
```

如果使用官方/远程镜像，也可以写成：

```yaml
image: calciumion/new-api:latest
```

但如果你要部署当前仓库里的本地改动，应使用前面的 `build` 方式自行构建镜像。

## 7. 启动顺序

首次部署建议先启动主节点，让它完成数据库迁移和初始化：

```bash
docker compose up -d --build new-api-1

docker logs -f new-api-1
```

确认没有数据库迁移错误后，再启动从节点：

```bash
docker compose up -d new-api-2
```

查看状态：

```bash
docker compose ps
```

健康检查：

```bash
curl http://127.0.0.1:3001/api/status
curl http://127.0.0.1:3002/api/status
```

访问地址：

```text
http://服务器IP:3001
http://服务器IP:3002
```

## 8. 扩容更多实例

复制 `new-api-2` 服务块，修改以下内容：

- 服务名：例如 `new-api-3`
- `container_name`：例如 `new-api-3`
- `NODE_NAME`：必须唯一，例如 `new-api-node-3`
- `NODE_TYPE`：新增实例通常设置为 `slave`
- 宿主机端口：例如 `3003:3000`
- 数据和日志目录：例如 `./data/node-3:/data`、`./logs/node-3:/app/logs`

创建目录并启动：

```bash
mkdir -p ./data/node-3 ./logs/node-3

docker compose up -d new-api-3
```

## 9. 主从节点说明

- `NODE_TYPE=master`：主节点，负责数据库迁移和部分定时任务。
- `NODE_TYPE=slave`：从节点，不执行数据库迁移和部分后台任务，只承接业务请求。
- 多实例部署时建议只保留一个 master。
- 如果 master 长时间停止，部分定时任务不会执行；API 请求仍可由 slave 处理。
- 升级时建议先启动/更新 master，确认迁移成功后再更新 slave。

## 10. 升级流程

建议升级前先备份 MySQL。

```bash
cd /opt/new-api

# 如果是在服务器源码构建，先更新源码；此处按你的代码发布方式执行
# git pull

# 先更新主节点
docker compose up -d --build new-api-1
docker logs -f new-api-1

# 确认主节点启动正常后，再更新从节点
docker compose up -d --build new-api-2
```

如果有更多从节点，按相同方式逐个更新。

## 11. 停止与重启

停止所有 new-api 实例：

```bash
docker compose down
```

重启单个实例：

```bash
docker compose restart new-api-1
```

查看日志：

```bash
docker logs -f new-api-1
docker logs -f new-api-2
```

## 12. 常见问题

### 12.1 new-api 连接不上 MySQL

检查：

```bash
docker exec -it new-api-1 sh
# 容器内测试 DNS 是否能解析，Debian 镜像通常可用 getent
getent hosts mysql
```

重点确认：

- `new-api`、MySQL 是否在同一个 Docker 网络。
- `SQL_DSN` 中的主机名是否等于 MySQL 容器名或网络别名。
- MySQL 用户是否允许 `'newapi'@'%'` 访问。
- 数据库字符集是否为 `utf8mb4`、`utf8`、`gbk`、`big5` 或 `gb18030`。

### 12.2 new-api 连接不上 Redis

检查：

```bash
docker exec -it new-api-1 sh
getent hosts redis
```

重点确认：

- Redis 容器名或网络别名是否正确。
- Redis 密码是否与 `REDIS_CONN_STRING` 一致。
- Redis 是否允许来自 Docker 网络内其他容器访问。

### 12.3 端口冲突

如果 `3001` 或 `3002` 已被占用，修改 compose 中宿主机端口即可：

```yaml
ports:
  - "3011:3000"
```

容器内部仍然保持 `3000`。

### 12.4 第一次登录密码在哪里

如果未设置 `INITIAL_ROOT_PASSWORD`，首次启动会在 master 节点日志里输出自动生成的 root 密码：

```bash
docker logs new-api-1 | grep -i -A 5 'Initial root password'
```

生产环境建议在第一次初始化前通过 `INITIAL_ROOT_PASSWORD` 指定强密码，初始化完成后可以从 env 文件中移除该变量。

## 13. 不推荐的部署方式

不建议多个实例使用 SQLite 或各自独立数据库。多实例必须共享同一个 MySQL / PostgreSQL 和 Redis，否则会出现登录态、缓存、并发控制、定时任务和业务数据不一致。
