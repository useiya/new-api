#!/bin/bash

# 数据库备份脚本
# 支持 MySQL、PostgreSQL、SQLite

set -e

# 配置
BACKUP_DIR="${BACKUP_DIR:-/backup}"
RETENTION_DAYS="${RETENTION_DAYS:-30}"
BACKUP_PASSWORD="${BACKUP_PASSWORD:-changeme}"
DATE=$(date +%Y%m%d_%H%M%S)

# 颜色输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

log() {
    echo -e "${GREEN}[$(date +'%Y-%m-%d %H:%M:%S')]${NC} $1"
}

error() {
    echo -e "${RED}[ERROR]${NC} $1" >&2
}

warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

# 创建备份目录
mkdir -p "$BACKUP_DIR"

# 检测数据库类型
detect_db_type() {
    if [ -n "$MYSQL_HOST" ] || [ -n "$MYSQL_DATABASE" ]; then
        echo "mysql"
    elif [ -n "$POSTGRES_HOST" ] || [ -n "$POSTGRES_DB" ]; then
        echo "postgres"
    elif [ -n "$SQLITE_PATH" ]; then
        echo "sqlite"
    else
        error "No database configuration found"
        exit 1
    fi
}

# MySQL 备份
backup_mysql() {
    log "Backing up MySQL database..."

    MYSQL_HOST="${MYSQL_HOST:-localhost}"
    MYSQL_PORT="${MYSQL_PORT:-3306}"
    MYSQL_USER="${MYSQL_USER:-root}"
    MYSQL_DATABASE="${MYSQL_DATABASE:-newapi}"

    BACKUP_FILE="$BACKUP_DIR/mysql_${MYSQL_DATABASE}_$DATE.sql.gz"

    mysqldump \
        -h "$MYSQL_HOST" \
        -P "$MYSQL_PORT" \
        -u "$MYSQL_USER" \
        -p"$MYSQL_PASSWORD" \
        --single-transaction \
        --routines \
        --triggers \
        --events \
        "$MYSQL_DATABASE" | gzip > "$BACKUP_FILE"

    log "MySQL backup completed: $BACKUP_FILE"
    echo "$BACKUP_FILE"
}

# PostgreSQL 备份
backup_postgres() {
    log "Backing up PostgreSQL database..."

    POSTGRES_HOST="${POSTGRES_HOST:-localhost}"
    POSTGRES_PORT="${POSTGRES_PORT:-5432}"
    POSTGRES_USER="${POSTGRES_USER:-postgres}"
    POSTGRES_DB="${POSTGRES_DB:-newapi}"

    BACKUP_FILE="$BACKUP_DIR/postgres_${POSTGRES_DB}_$DATE.sql.gz"

    PGPASSWORD="$POSTGRES_PASSWORD" pg_dump \
        -h "$POSTGRES_HOST" \
        -p "$POSTGRES_PORT" \
        -U "$POSTGRES_USER" \
        -d "$POSTGRES_DB" \
        --format=plain | gzip > "$BACKUP_FILE"

    log "PostgreSQL backup completed: $BACKUP_FILE"
    echo "$BACKUP_FILE"
}

# SQLite 备份
backup_sqlite() {
    log "Backing up SQLite database..."

    SQLITE_PATH="${SQLITE_PATH:-./data/new-api.db}"

    if [ ! -f "$SQLITE_PATH" ]; then
        error "SQLite database not found: $SQLITE_PATH"
        exit 1
    fi

    BACKUP_FILE="$BACKUP_DIR/sqlite_$DATE.db.gz"

    sqlite3 "$SQLITE_PATH" ".backup /tmp/backup_$DATE.db"
    gzip -c "/tmp/backup_$DATE.db" > "$BACKUP_FILE"
    rm -f "/tmp/backup_$DATE.db"

    log "SQLite backup completed: $BACKUP_FILE"
    echo "$BACKUP_FILE"
}

# 加密备份
encrypt_backup() {
    local backup_file="$1"
    local encrypted_file="${backup_file}.enc"

    log "Encrypting backup..."

    openssl enc -aes-256-cbc -salt \
        -in "$backup_file" \
        -out "$encrypted_file" \
        -pass pass:"$BACKUP_PASSWORD"

    rm -f "$backup_file"

    log "Backup encrypted: $encrypted_file"
    echo "$encrypted_file"
}

# 验证备份
verify_backup() {
    local backup_file="$1"

    log "Verifying backup..."

    if [ ! -f "$backup_file" ]; then
        error "Backup file not found: $backup_file"
        return 1
    fi

    local file_size=$(stat -f%z "$backup_file" 2>/dev/null || stat -c%s "$backup_file" 2>/dev/null)

    if [ "$file_size" -lt 1024 ]; then
        error "Backup file is too small (< 1KB), probably failed"
        return 1
    fi

    log "Backup verified successfully (size: $((file_size / 1024)) KB)"
    return 0
}

# 清理旧备份
cleanup_old_backups() {
    log "Cleaning up old backups (retention: $RETENTION_DAYS days)..."

    find "$BACKUP_DIR" -name "*.sql.gz*" -type f -mtime +$RETENTION_DAYS -delete
    find "$BACKUP_DIR" -name "*.db.gz*" -type f -mtime +$RETENTION_DAYS -delete

    log "Old backups cleaned up"
}

# 发送通知（可选）
send_notification() {
    local status="$1"
    local message="$2"

    # 这里可以集成 Slack、Email 等通知
    # 示例：curl -X POST webhook_url -d "{\"text\":\"$message\"}"

    log "Notification: $status - $message"
}

# 主函数
main() {
    log "Starting database backup..."

    DB_TYPE=$(detect_db_type)
    log "Detected database type: $DB_TYPE"

    # 执行备份
    case "$DB_TYPE" in
        mysql)
            backup_file=$(backup_mysql)
            ;;
        postgres)
            backup_file=$(backup_postgres)
            ;;
        sqlite)
            backup_file=$(backup_sqlite)
            ;;
        *)
            error "Unsupported database type: $DB_TYPE"
            exit 1
            ;;
    esac

    # 验证备份
    if ! verify_backup "$backup_file"; then
        error "Backup verification failed"
        send_notification "FAILED" "Backup verification failed"
        exit 1
    fi

    # 加密备份
    encrypted_file=$(encrypt_backup "$backup_file")

    # 清理旧备份
    cleanup_old_backups

    log "Backup completed successfully: $encrypted_file"
    send_notification "SUCCESS" "Backup completed: $encrypted_file"
}

# 运行主函数
main "$@"
