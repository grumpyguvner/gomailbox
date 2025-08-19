#!/bin/bash

# Database Backup Script for GoMailbox
# This script performs automated backups of the PostgreSQL database
# It should be run via cron for regular backups

set -euo pipefail

# Configuration - these should be set via environment variables
DB_HOST="${GOMAILBOX_DATABASE_HOST:-localhost}"
DB_PORT="${GOMAILBOX_DATABASE_PORT:-5432}"
DB_NAME="${GOMAILBOX_DATABASE_DBNAME:-maildb}"
DB_USER="${GOMAILBOX_DATABASE_USER:-app_writer}"
BACKUP_DIR="${BACKUP_DIR:-/var/backups/gomailbox}"
RETENTION_DAYS="${BACKUP_RETENTION_DAYS:-30}"
S3_BUCKET="${BACKUP_S3_BUCKET:-}"
ENCRYPTION_KEY="${BACKUP_ENCRYPTION_KEY:-}"

# Create backup directory if it doesn't exist
mkdir -p "$BACKUP_DIR"

# Generate backup filename with timestamp
TIMESTAMP=$(date +%Y%m%d_%H%M%S)
BACKUP_FILE="$BACKUP_DIR/maildb_${TIMESTAMP}.sql.gz"
ENCRYPTED_FILE="${BACKUP_FILE}.enc"

# Function to log messages
log() {
    echo "[$(date '+%Y-%m-%d %H:%M:%S')] $1"
}

# Function to handle errors
error_exit() {
    log "ERROR: $1"
    exit 1
}

# Check if required tools are installed
command -v pg_dump >/dev/null 2>&1 || error_exit "pg_dump is not installed"
command -v gzip >/dev/null 2>&1 || error_exit "gzip is not installed"

if [ -n "$ENCRYPTION_KEY" ]; then
    command -v openssl >/dev/null 2>&1 || error_exit "openssl is not installed (required for encryption)"
fi

if [ -n "$S3_BUCKET" ]; then
    command -v aws >/dev/null 2>&1 || error_exit "AWS CLI is not installed (required for S3 upload)"
fi

log "Starting database backup for $DB_NAME"

# Perform the backup
export PGPASSWORD="${GOMAILBOX_DATABASE_PASSWORD:-}"
if [ -z "$PGPASSWORD" ]; then
    error_exit "Database password not set (GOMAILBOX_DATABASE_PASSWORD)"
fi

# Use pg_dump with custom format for better compression and parallelism
pg_dump \
    -h "$DB_HOST" \
    -p "$DB_PORT" \
    -U "$DB_USER" \
    -d "$DB_NAME" \
    --format=custom \
    --compress=9 \
    --no-password \
    --verbose \
    --file="$BACKUP_FILE" 2>&1 | while read line; do
        log "pg_dump: $line"
    done

if [ ${PIPESTATUS[0]} -ne 0 ]; then
    error_exit "pg_dump failed"
fi

# Get backup size
BACKUP_SIZE=$(du -h "$BACKUP_FILE" | cut -f1)
log "Backup completed: $BACKUP_FILE (size: $BACKUP_SIZE)"

# Encrypt backup if encryption key is provided
if [ -n "$ENCRYPTION_KEY" ]; then
    log "Encrypting backup..."
    openssl enc -aes-256-cbc \
        -salt \
        -in "$BACKUP_FILE" \
        -out "$ENCRYPTED_FILE" \
        -pass pass:"$ENCRYPTION_KEY"
    
    if [ $? -eq 0 ]; then
        rm "$BACKUP_FILE"
        BACKUP_FILE="$ENCRYPTED_FILE"
        log "Backup encrypted successfully"
    else
        error_exit "Encryption failed"
    fi
fi

# Upload to S3 if configured
if [ -n "$S3_BUCKET" ]; then
    log "Uploading backup to S3: s3://$S3_BUCKET/database-backups/$(basename $BACKUP_FILE)"
    aws s3 cp "$BACKUP_FILE" "s3://$S3_BUCKET/database-backups/$(basename $BACKUP_FILE)" \
        --storage-class STANDARD_IA \
        --server-side-encryption AES256
    
    if [ $? -eq 0 ]; then
        log "Upload to S3 completed successfully"
    else
        error_exit "S3 upload failed"
    fi
fi

# Clean up old local backups
log "Cleaning up backups older than $RETENTION_DAYS days"
find "$BACKUP_DIR" -name "maildb_*.sql.gz*" -type f -mtime +$RETENTION_DAYS -delete

# Clean up old S3 backups if configured
if [ -n "$S3_BUCKET" ]; then
    log "Cleaning up S3 backups older than $RETENTION_DAYS days"
    aws s3 ls "s3://$S3_BUCKET/database-backups/" | while read -r line; do
        createDate=$(echo $line | awk '{print $1" "$2}')
        createDate=$(date -d "$createDate" +%s)
        olderThan=$(date -d "$RETENTION_DAYS days ago" +%s)
        if [[ $createDate -lt $olderThan ]]; then
            fileName=$(echo $line | awk '{print $4}')
            if [[ $fileName == maildb_*.sql.gz* ]]; then
                log "Deleting old S3 backup: $fileName"
                aws s3 rm "s3://$S3_BUCKET/database-backups/$fileName"
            fi
        fi
    done
fi

# Verify backup integrity (basic check)
if [ -f "$BACKUP_FILE" ]; then
    if [ -n "$ENCRYPTION_KEY" ]; then
        # For encrypted files, just check if file exists and has size > 0
        if [ -s "$BACKUP_FILE" ]; then
            log "Backup verification passed (encrypted file exists and has content)"
        else
            error_exit "Backup verification failed: encrypted file is empty"
        fi
    else
        # For unencrypted files, we can do a more thorough check
        pg_restore --list "$BACKUP_FILE" > /dev/null 2>&1
        if [ $? -eq 0 ]; then
            log "Backup verification passed"
        else
            error_exit "Backup verification failed: corrupted backup file"
        fi
    fi
fi

log "Backup process completed successfully"

# Send notification if webhook URL is configured
WEBHOOK_URL="${BACKUP_WEBHOOK_URL:-}"
if [ -n "$WEBHOOK_URL" ]; then
    curl -X POST "$WEBHOOK_URL" \
        -H "Content-Type: application/json" \
        -d "{\"text\":\"Database backup completed successfully\",\"backup_file\":\"$(basename $BACKUP_FILE)\",\"size\":\"$BACKUP_SIZE\"}" \
        2>/dev/null || log "Warning: Failed to send webhook notification"
fi

exit 0