# 数据库备份和恢复指南

## 概述

本项目提供了完整的数据库备份和恢复解决方案，支持 MySQL、PostgreSQL 和 SQLite。

## 功能特性

- ✅ 支持 3 种数据库（MySQL、PostgreSQL、SQLite）
- ✅ 自动检测数据库类型
- ✅ AES-256-CBC 加密备份
- ✅ 自动清理过期备份（默认 30 天）
- ✅ 备份验证
- ✅ 恢复前确认
- ✅ 支持定时任务

---

## 快速开始

### 1. 配置环境变量

```bash
# MySQL
export MYSQL_HOST=localhost
export MYSQL_PORT=3306
export MYSQL_USER=root
export MYSQL_PASSWORD=your_password
export MYSQL_DATABASE=newapi

# PostgreSQL
export POSTGRES_HOST=localhost
export POSTGRES_PORT=5432
export POSTGRES_USER=postgres
export POSTGRES_PASSWORD=your_password
export POSTGRES_DB=newapi

# SQLite
export SQLITE_PATH=./data/new-api.db

# 备份配置
export BACKUP_DIR=/backup
export RETENTION_DAYS=30
export BACKUP_PASSWORD=your_secure_password
```

### 2. 手动备份

```bash
# 赋予执行权限
chmod +x scripts/backup.sh scripts/restore.sh

# 执行备份
./scripts/backup.sh
```

输出示例：
```
[2026-06-21 12:00:00] Starting database backup...
[2026-06-21 12:00:00] Detected database type: mysql
[2026-06-21 12:00:00] Backing up MySQL database...
[2026-06-21 12:00:05] MySQL backup completed: /backup/mysql_newapi_20260621_120000.sql.gz
[2026-06-21 12:00:05] Verifying backup...
[2026-06-21 12:00:05] Backup verified successfully (size: 2048 KB)
[2026-06-21 12:00:05] Encrypting backup...
[2026-06-21 12:00:06] Backup encrypted: /backup/mysql_newapi_20260621_120000.sql.gz.enc
[2026-06-21 12:00:06] Cleaning up old backups (retention: 30 days)...
[2026-06-21 12:00:06] Backup completed successfully
```

### 3. 恢复备份

```bash
# MySQL
./scripts/restore.sh \
  -f /backup/mysql_newapi_20260621_120000.sql.gz.enc \
  -t mysql

# PostgreSQL
./scripts/restore.sh \
  -f /backup/postgres_newapi_20260621_120000.sql.gz.enc \
  -t postgres

# SQLite
./scripts/restore.sh \
  -f /backup/sqlite_20260621_120000.db.gz.enc \
  -t sqlite
```

---

## 定时备份设置

### 使用 Cron

```bash
# 编辑 crontab
crontab -e

# 每天凌晨 2 点备份
0 2 * * * /path/to/new-api/scripts/backup.sh >> /var/log/backup.log 2>&1

# 每周日凌晨 3 点备份
0 3 * * 0 /path/to/new-api/scripts/backup.sh >> /var/log/backup.log 2>&1

# 每 6 小时备份
0 */6 * * * /path/to/new-api/scripts/backup.sh >> /var/log/backup.log 2>&1
```

### 使用 systemd Timer

创建 `/etc/systemd/system/backup.service`:
```ini
[Unit]
Description=Database Backup
After=network.target

[Service]
Type=oneshot
User=root
WorkingDirectory=/path/to/new-api
ExecStart=/path/to/new-api/scripts/backup.sh
StandardOutput=journal
StandardError=journal
```

创建 `/etc/systemd/system/backup.timer`:
```ini
[Unit]
Description=Daily Database Backup
Requires=backup.service

[Timer]
OnCalendar=daily
OnCalendar=02:00
Persistent=true

[Install]
WantedBy=timers.target
```

启用定时器：
```bash
sudo systemctl daemon-reload
sudo systemctl enable backup.timer
sudo systemctl start backup.timer

# 查看状态
sudo systemctl status backup.timer
sudo systemctl list-timers
```

---

## Docker 环境备份

### docker-compose.yml

```yaml
version: '3.8'

services:
  backup:
    image: new-api:latest
    volumes:
      - ./data:/data
      - ./backup:/backup
      - ./scripts:/scripts
    environment:
      - SQLITE_PATH=/data/new-api.db
      - BACKUP_DIR=/backup
      - RETENTION_DAYS=30
      - BACKUP_PASSWORD=${BACKUP_PASSWORD}
    command: /scripts/backup.sh
    restart: "no"
```

使用：
```bash
# 执行备份
docker-compose run --rm backup

# 定时执行（使用宿主机 cron）
0 2 * * * docker-compose -f /path/to/docker-compose.yml run --rm backup
```

---

## 备份到远程存储

### S3 / OSS

在 `backup.sh` 末尾添加：
```bash
# AWS S3
aws s3 cp "$encrypted_file" s3://your-bucket/backups/

# Aliyun OSS
ossutil cp "$encrypted_file" oss://your-bucket/backups/
```

### Rsync 到远程服务器

```bash
# 在 backup.sh 末尾添加
rsync -avz --delete \
  "$BACKUP_DIR/" \
  user@backup-server:/remote/backup/path/
```

---

## 安全建议

### 1. 加密密码管理

```bash
# 使用环境变量文件
cat > .env.backup << EOF
BACKUP_PASSWORD=$(openssl rand -base64 32)
MYSQL_PASSWORD=your_db_password
EOF

chmod 600 .env.backup

# 加载环境变量
source .env.backup
```

### 2. 权限设置

```bash
# 备份目录权限
chmod 700 /backup
chown root:root /backup

# 脚本权限
chmod 700 scripts/backup.sh scripts/restore.sh
```

### 3. 备份验证测试

建议定期测试恢复流程：
```bash
# 每月测试一次恢复
# 1. 恢复到测试数据库
# 2. 验证数据完整性
# 3. 记录测试结果
```

---

## 监控和告警

### 集成 Prometheus

在 `backup.sh` 中添加指标推送：
```bash
# Pushgateway
echo "backup_success 1" | curl --data-binary @- \
  http://pushgateway:9091/metrics/job/backup
```

### Slack 通知

```bash
send_notification() {
    local status="$1"
    local message="$2"
    
    curl -X POST https://hooks.slack.com/services/YOUR/WEBHOOK/URL \
      -H 'Content-Type: application/json' \
      -d "{\"text\":\"Backup $status: $message\"}"
}
```

---

## 故障排查

### 备份失败

```bash
# 检查磁盘空间
df -h /backup

# 检查数据库连接
mysql -h $MYSQL_HOST -u $MYSQL_USER -p$MYSQL_PASSWORD -e "SHOW DATABASES;"

# 查看日志
tail -f /var/log/backup.log
```

### 恢复失败

```bash
# 验证备份文件
file /backup/mysql_newapi_20260621_120000.sql.gz.enc

# 手动解密测试
openssl enc -aes-256-cbc -d \
  -in backup.sql.gz.enc \
  -out backup.sql.gz \
  -pass pass:your_password
```

---

## 最佳实践

1. **3-2-1 备份规则**
   - 3 份备份副本
   - 2 种不同存储介质
   - 1 份异地备份

2. **定期测试恢复**
   - 每月至少测试一次
   - 记录恢复时间
   - 验证数据完整性

3. **监控备份任务**
   - 备份成功/失败告警
   - 磁盘空间监控
   - 备份文件大小趋势

4. **备份保留策略**
   - 每日备份：保留 7 天
   - 每周备份：保留 4 周
   - 每月备份：保留 12 个月

---

## 参考资料

- [MySQL Backup and Recovery](https://dev.mysql.com/doc/refman/8.0/en/backup-and-recovery.html)
- [PostgreSQL Backup](https://www.postgresql.org/docs/current/backup.html)
- [SQLite Backup](https://www.sqlite.org/backup.html)
