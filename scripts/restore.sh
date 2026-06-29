#!/bin/bash

# 数据库恢复脚本
# 支持 MySQL、PostgreSQL、SQLite

set -e

# 配置
BACKUP_DIR="${BACKUP_DIR:-/backup}"
BACKUP_PASSWORD="${BACKUP_PASSWORD:-changeme}"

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

usage() {
    cat << EOF
Usage: $0 [OPTIONS]

Options:
    -f, --file FILE         Backup file to restore
    -t, --type TYPE         Database type (mysql|postgres|sqlite)
    -h, --help              Show this help message

Examples:
    $0 -f /backup/mysql_newapi_20260621_120000.sql.gz.enc -t mysql
    $0 -f /backup/sqlite_20260621_120000.db.gz.enc -t sqlite
EOF
    exit 1
}

# 解密备份
decrypt_backup() {
    local encrypted_file="$1"
    local decrypted_file="${encrypted_file%.enc}"

    log "Decrypting backup..."

    openssl enc -aes-256-cbc -d \
        -in "$encrypted_file" \
        -out "$decrypted_file" \
        -pass pass:"$BACKUP_PASSWORD"

    log "Backup decrypted: $decrypted_file"
    echo "$decrypted_file"
}

# 恢复 MySQL
restore_mysql() {
    local backup_file="$1"

    log "Restoring MySQL database..."

    MYSQL_HOST="${MYSQL_HOST:-localhost}"
    MYSQL_PORT="${MYSQL_PORT:-3306}"
    MYSQL_USER="${MYSQL_USER:-root}"
    MYSQL_DATABASE="${MYSQL_DATABASE:-newapi}"

    # 确认操作
    warn "This will OVERWRITE the existing database: $MYSQL_DATABASE"
    read -p "Are you sure? (yes/no): " confirm
    if [ "$confirm" != "yes" ]; then
        log "Restore cancelled"
        exit 0
    fi

    # 恢复
    gunzip -c "$backup_file" | mysql \
        -h "$MYSQL_HOST" \
        -P "$MYSQL_PORT" \
        -u "$MYSQL_USER" \
        -p"$MYSQL_PASSWORD" \
        "$MYSQL_DATABASE"

    log "MySQL restore completed"
}

# 恢复 PostgreSQL
restore_postgres() {
    local backup_file="$1"

    log "Restoring PostgreSQL database..."

    POSTGRES_HOST="${POSTGRES_HOST:-localhost}"
    POSTGRES_PORT="${POSTGRES_PORT:-5432}"
    POSTGRES_USER="${POSTGRES_USER:-postgres}"
    POSTGRES_DB="${POSTGRES_DB:-newapi}"

    warn "This will OVERWRITE the existing database: $POSTGRES_DB"
    read -p "Are you sure? (yes/no): " confirm
    if [ "$confirm" != "yes" ]; then
        log "Restore cancelled"
        exit 0
    fi

    gunzip -c "$backup_file" | PGPASSWORD="$POSTGRES_PASSWORD" psql \
        -h "$POSTGRES_HOST" \
        -p "$POSTGRES_PORT" \
        -U "$POSTGRES_USER" \
        -d "$POSTGRES_DB"

    log "PostgreSQL restore completed"
}

# 恢复 SQLite
restore_sqlite() {
    local backup_file="$1"

    log "Restoring SQLite database..."

    SQLITE_PATH="${SQLITE_PATH:-./data/new-api.db}"

    # 备份当前数据库
    if [ -f "$SQLITE_PATH" ]; then
        warn "Current database will be backed up to: ${SQLITE_PATH}.bak"
        cp "$SQLITE_PATH" "${SQLITE_PATH}.bak"
    fi

    # 恢复
    gunzip -c "$backup_file" > "$SQLITE_PATH"

    log "SQLite restore completed"
}

# 主函数
main() {
    local backup_file=""
    local db_type=""

    # 解析参数
    while [[ $# -gt 0 ]]; do
        case $1 in
            -f|--file)
                backup_file="$2"
                shift 2
                ;;
            -t|--type)
                db_type="$2"
                shift 2
                ;;
            -h|--help)
                usage
                ;;
            *)
                error "Unknown option: $1"
                usage
                ;;
        esac
    done

    # 验证参数
    if [ -z "$backup_file" ] || [ -z "$db_type" ]; then
        error "Missing required options"
        usage
    fi

    if [ ! -f "$backup_file" ]; then
        error "Backup file not found: $backup_file"
        exit 1
    fi

    log "Starting database restore..."
    log "Backup file: $backup_file"
    log "Database type: $db_type"

    # 解密备份
    if [[ "$backup_file" == *.enc ]]; then
        decrypted_file=$(decrypt_backup "$backup_file")
        backup_file="$decrypted_file"
    fi

    # 执行恢复
    case "$db_type" in
        mysql)
            restore_mysql "$backup_file"
            ;;
        postgres)
            restore_postgres "$backup_file"
            ;;
        sqlite)
            restore_sqlite "$backup_file"
            ;;
        *)
            error "Unsupported database type: $db_type"
            exit 1
            ;;
    esac

    # 清理临时文件
    if [[ "$backup_file" != *.enc ]]; then
        rm -f "$backup_file"
    fi

    log "Restore completed successfully"
}

# 运行主函数
main "$@"
