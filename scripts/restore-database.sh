#!/bin/bash

# Database Restore Script for GoMailbox
# This script restores a PostgreSQL database from a backup

set -euo pipefail

# Configuration
DB_HOST="${GOMAILBOX_DATABASE_HOST:-localhost}"
DB_PORT="${GOMAILBOX_DATABASE_PORT:-5432}"
DB_NAME="${GOMAILBOX_DATABASE_DBNAME:-maildb}"
DB_USER="${GOMAILBOX_DATABASE_USER:-app_writer}"
BACKUP_DIR="${BACKUP_DIR:-/var/backups/gomailbox}"
S3_BUCKET="${BACKUP_S3_BUCKET:-}"
ENCRYPTION_KEY="${BACKUP_ENCRYPTION_KEY:-}"

# Function to log messages
log() {
    echo "[$(date '+%Y-%m-%d %H:%M:%S')] $1"
}

# Function to handle errors
error_exit() {
    log "ERROR: $1"
    exit 1
}

# Check for backup file argument
if [ $# -eq 0 ]; then
    echo "Usage: $0 <backup-file> [--force]"
    echo ""
    echo "Examples:"
    echo "  $0 maildb_20240101_120000.sql.gz"
    echo "  $0 s3://bucket/database-backups/maildb_20240101_120000.sql.gz"
    echo "  $0 latest  # Restore from latest local backup"
    echo ""
    echo "Options:"
    echo "  --force  Skip confirmation prompt"
    exit 1
fi

BACKUP_FILE="$1"
FORCE_RESTORE="${2:-}"
TEMP_FILE=""

# Check if required tools are installed
command -v pg_restore >/dev/null 2>&1 || error_exit "pg_restore is not installed"
command -v psql >/dev/null 2>&1 || error_exit "psql is not installed"

if [ -n "$ENCRYPTION_KEY" ]; then
    command -v openssl >/dev/null 2>&1 || error_exit "openssl is not installed (required for decryption)"
fi

# Handle special case: latest
if [ "$BACKUP_FILE" = "latest" ]; then
    log "Finding latest backup..."
    BACKUP_FILE=$(ls -t "$BACKUP_DIR"/maildb_*.sql.gz* 2>/dev/null | head -n1)
    if [ -z "$BACKUP_FILE" ]; then
        error_exit "No backups found in $BACKUP_DIR"
    fi
    log "Latest backup: $BACKUP_FILE"
fi

# Handle S3 downloads
if [[ "$BACKUP_FILE" == s3://* ]]; then
    command -v aws >/dev/null 2>&1 || error_exit "AWS CLI is not installed (required for S3)"
    
    TEMP_FILE="/tmp/restore_$(basename $BACKUP_FILE)"
    log "Downloading backup from S3..."
    aws s3 cp "$BACKUP_FILE" "$TEMP_FILE" || error_exit "Failed to download from S3"
    BACKUP_FILE="$TEMP_FILE"
fi

# Check if backup file exists
if [ ! -f "$BACKUP_FILE" ]; then
    error_exit "Backup file not found: $BACKUP_FILE"
fi

log "Backup file: $BACKUP_FILE"

# Decrypt if needed
if [[ "$BACKUP_FILE" == *.enc ]]; then
    if [ -z "$ENCRYPTION_KEY" ]; then
        error_exit "Backup is encrypted but BACKUP_ENCRYPTION_KEY is not set"
    fi
    
    DECRYPTED_FILE="${BACKUP_FILE%.enc}"
    log "Decrypting backup..."
    openssl enc -aes-256-cbc -d \
        -in "$BACKUP_FILE" \
        -out "$DECRYPTED_FILE" \
        -pass pass:"$ENCRYPTION_KEY" || error_exit "Decryption failed"
    
    BACKUP_FILE="$DECRYPTED_FILE"
fi

# Verify backup file
log "Verifying backup file..."
pg_restore --list "$BACKUP_FILE" > /dev/null 2>&1 || error_exit "Invalid backup file"

# Confirm restore
if [ "$FORCE_RESTORE" != "--force" ]; then
    echo ""
    echo "WARNING: This will restore the database from backup."
    echo "Database: $DB_NAME on $DB_HOST:$DB_PORT"
    echo "Backup: $(basename $BACKUP_FILE)"
    echo ""
    read -p "Are you sure you want to continue? (yes/no): " confirm
    if [ "$confirm" != "yes" ]; then
        log "Restore cancelled by user"
        exit 0
    fi
fi

export PGPASSWORD="${GOMAILBOX_DATABASE_PASSWORD:-}"
if [ -z "$PGPASSWORD" ]; then
    error_exit "Database password not set (GOMAILBOX_DATABASE_PASSWORD)"
fi

# Create restore script
RESTORE_SCRIPT="/tmp/restore_script_$$.sql"
cat > "$RESTORE_SCRIPT" << EOF
-- Terminate existing connections
SELECT pg_terminate_backend(pid)
FROM pg_stat_activity
WHERE datname = '$DB_NAME' AND pid <> pg_backend_pid();

-- Drop and recreate database
DROP DATABASE IF EXISTS ${DB_NAME}_restore_tmp;
CREATE DATABASE ${DB_NAME}_restore_tmp WITH OWNER $DB_USER;
EOF

log "Creating temporary restore database..."
psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d postgres -f "$RESTORE_SCRIPT" || error_exit "Failed to create restore database"

log "Restoring backup to temporary database..."
pg_restore \
    -h "$DB_HOST" \
    -p "$DB_PORT" \
    -U "$DB_USER" \
    -d "${DB_NAME}_restore_tmp" \
    --no-password \
    --verbose \
    --no-owner \
    --no-privileges \
    "$BACKUP_FILE" 2>&1 | while read line; do
        log "pg_restore: $line"
    done

if [ ${PIPESTATUS[0]} -ne 0 ]; then
    # Clean up temporary database
    psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d postgres \
        -c "DROP DATABASE IF EXISTS ${DB_NAME}_restore_tmp;" 2>/dev/null
    error_exit "Restore failed"
fi

# Swap databases
log "Swapping databases..."
cat > "$RESTORE_SCRIPT" << EOF
-- Terminate connections to original database
SELECT pg_terminate_backend(pid)
FROM pg_stat_activity
WHERE datname = '$DB_NAME' AND pid <> pg_backend_pid();

-- Rename databases
ALTER DATABASE $DB_NAME RENAME TO ${DB_NAME}_backup_$(date +%Y%m%d_%H%M%S);
ALTER DATABASE ${DB_NAME}_restore_tmp RENAME TO $DB_NAME;
EOF

psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d postgres -f "$RESTORE_SCRIPT" || error_exit "Failed to swap databases"

# Re-apply permissions
log "Re-applying database permissions..."
cat > "$RESTORE_SCRIPT" << EOF
-- Grant permissions to roles
GRANT CONNECT ON DATABASE $DB_NAME TO dovecot_reader;
GRANT CONNECT ON DATABASE $DB_NAME TO app_writer;

\c $DB_NAME

-- Grant schema permissions
GRANT USAGE ON SCHEMA public TO dovecot_reader;
GRANT ALL PRIVILEGES ON SCHEMA public TO app_writer;

-- Grant table permissions
GRANT SELECT ON ALL TABLES IN SCHEMA public TO dovecot_reader;
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO app_writer;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO app_writer;
EOF

psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d postgres -f "$RESTORE_SCRIPT" || log "Warning: Failed to apply some permissions"

# Clean up
rm -f "$RESTORE_SCRIPT"
if [ -n "$TEMP_FILE" ] && [ -f "$TEMP_FILE" ]; then
    rm -f "$TEMP_FILE"
fi
if [[ "$BACKUP_FILE" == */tmp/* ]]; then
    rm -f "$BACKUP_FILE"
fi

log "Database restore completed successfully"
log "Previous database renamed to: ${DB_NAME}_backup_$(date +%Y%m%d_%H%M%S)"

# Send notification if webhook URL is configured
WEBHOOK_URL="${BACKUP_WEBHOOK_URL:-}"
if [ -n "$WEBHOOK_URL" ]; then
    curl -X POST "$WEBHOOK_URL" \
        -H "Content-Type: application/json" \
        -d "{\"text\":\"Database restore completed successfully\",\"backup_file\":\"$(basename $1)\"}" \
        2>/dev/null || log "Warning: Failed to send webhook notification"
fi

exit 0