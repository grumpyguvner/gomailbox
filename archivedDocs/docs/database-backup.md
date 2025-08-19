# Database Backup and Recovery Guide

## Overview

This guide covers the backup and recovery procedures for the GoMailbox PostgreSQL database. Regular backups are critical for disaster recovery and data protection.

## Backup Strategy

### Backup Types

1. **Full Backups**: Complete database dumps using `pg_dump`
2. **Continuous Archiving**: WAL archiving for point-in-time recovery (PITR)
3. **Logical Replication**: For high availability setups

### Backup Schedule

- **Daily**: Full backup at 2 AM local time
- **Weekly**: Full backup with extended retention on Sundays
- **Monthly**: Full backup with long-term retention on the 1st

### Retention Policy

- Daily backups: 7 days
- Weekly backups: 4 weeks
- Monthly backups: 12 months
- S3 archives: 5 years (compliance requirement)

## Setup Instructions

### 1. Environment Configuration

Create `/etc/gomailbox/backup.env`:

```bash
# Database connection
GOMAILBOX_DATABASE_HOST=localhost
GOMAILBOX_DATABASE_PORT=5432
GOMAILBOX_DATABASE_DBNAME=maildb
GOMAILBOX_DATABASE_USER=app_writer
GOMAILBOX_DATABASE_PASSWORD=your-secure-password

# Backup settings
BACKUP_DIR=/var/backups/gomailbox
BACKUP_RETENTION_DAYS=7

# S3 configuration (optional)
BACKUP_S3_BUCKET=your-backup-bucket
AWS_DEFAULT_REGION=us-east-1

# Encryption (recommended)
BACKUP_ENCRYPTION_KEY=your-encryption-key

# Notifications (optional)
BACKUP_WEBHOOK_URL=https://your-webhook-url
```

### 2. Create Backup User

For security, create a dedicated backup user:

```sql
CREATE ROLE backup_user WITH LOGIN PASSWORD 'secure-backup-password';
GRANT CONNECT ON DATABASE maildb TO backup_user;
GRANT USAGE ON SCHEMA public TO backup_user;
GRANT SELECT ON ALL TABLES IN SCHEMA public TO backup_user;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT ON TABLES TO backup_user;
```

### 3. Install Backup Scripts

```bash
# Copy scripts
sudo cp scripts/backup-database.sh /usr/local/bin/
sudo cp scripts/restore-database.sh /usr/local/bin/
sudo chmod +x /usr/local/bin/backup-database.sh
sudo chmod +x /usr/local/bin/restore-database.sh

# Create backup directory
sudo mkdir -p /var/backups/gomailbox
sudo chown postgres:postgres /var/backups/gomailbox
```

### 4. Configure Cron Jobs

Add to `/etc/cron.d/gomailbox-backup`:

```cron
# GoMailbox Database Backups
# m h  dom mon dow   user    command

# Daily backup at 2 AM
0 2 * * *     postgres  . /etc/gomailbox/backup.env && /usr/local/bin/backup-database.sh >> /var/log/gomailbox-backup.log 2>&1

# Weekly backup on Sunday at 3 AM with extended retention
0 3 * * 0     postgres  . /etc/gomailbox/backup.env && BACKUP_RETENTION_DAYS=28 /usr/local/bin/backup-database.sh >> /var/log/gomailbox-backup.log 2>&1

# Monthly backup on the 1st at 4 AM with long retention
0 4 1 * *     postgres  . /etc/gomailbox/backup.env && BACKUP_RETENTION_DAYS=365 /usr/local/bin/backup-database.sh >> /var/log/gomailbox-backup.log 2>&1

# Backup verification every day at 5 AM
0 5 * * *     postgres  /usr/local/bin/verify-backups.sh >> /var/log/gomailbox-backup.log 2>&1
```

### 5. Setup Log Rotation

Create `/etc/logrotate.d/gomailbox-backup`:

```
/var/log/gomailbox-backup.log {
    daily
    rotate 30
    compress
    delaycompress
    missingok
    notifempty
    create 640 postgres postgres
}
```

## Backup Procedures

### Manual Backup

```bash
# Source environment
source /etc/gomailbox/backup.env

# Run backup
/usr/local/bin/backup-database.sh
```

### Verify Backup

```bash
# List recent backups
ls -lth /var/backups/gomailbox/ | head -10

# Verify backup integrity
pg_restore --list /var/backups/gomailbox/maildb_20240101_120000.sql.gz
```

### Upload to S3

```bash
# Manual upload
aws s3 cp /var/backups/gomailbox/maildb_20240101_120000.sql.gz \
    s3://your-backup-bucket/database-backups/ \
    --storage-class GLACIER
```

## Recovery Procedures

### 1. Restore from Local Backup

```bash
# Restore latest backup
/usr/local/bin/restore-database.sh latest

# Restore specific backup
/usr/local/bin/restore-database.sh /var/backups/gomailbox/maildb_20240101_120000.sql.gz

# Force restore without confirmation
/usr/local/bin/restore-database.sh maildb_20240101_120000.sql.gz --force
```

### 2. Restore from S3

```bash
# Set AWS credentials
export AWS_ACCESS_KEY_ID=your-key
export AWS_SECRET_ACCESS_KEY=your-secret

# Restore from S3
/usr/local/bin/restore-database.sh s3://your-backup-bucket/database-backups/maildb_20240101_120000.sql.gz
```

### 3. Point-in-Time Recovery (PITR)

For PITR, you need WAL archiving enabled:

```bash
# In postgresql.conf
wal_level = replica
archive_mode = on
archive_command = 'test ! -f /var/backups/gomailbox/wal/%f && cp %p /var/backups/gomailbox/wal/%f'

# Restore to specific time
pg_basebackup -D /var/lib/postgresql/recovered -X stream
echo "recovery_target_time = '2024-01-01 12:00:00'" >> /var/lib/postgresql/recovered/recovery.conf
```

## Monitoring and Alerts

### Health Checks

The backup script includes verification steps:
- File integrity check using `pg_restore --list`
- Size verification (backup should not be empty)
- S3 upload verification

### Monitoring Metrics

Monitor these metrics:
- Backup success/failure rate
- Backup size trends
- Backup duration
- Storage usage

### Alert Conditions

Set up alerts for:
- Backup failure (exit code != 0)
- Backup size < expected threshold
- Backup older than 24 hours
- Storage space < 20% free

## Disaster Recovery Plan

### RTO and RPO Targets

- **RTO (Recovery Time Objective)**: 2 hours
- **RPO (Recovery Point Objective)**: 24 hours

### Recovery Steps

1. **Assessment** (15 minutes)
   - Determine extent of data loss
   - Identify most recent valid backup

2. **Preparation** (15 minutes)
   - Notify stakeholders
   - Prepare recovery environment
   - Download backup from S3 if needed

3. **Recovery** (30 minutes)
   - Run restore script
   - Verify database integrity
   - Re-apply recent configuration changes

4. **Validation** (30 minutes)
   - Run application health checks
   - Verify user authentication works
   - Check email delivery functionality

5. **Communication** (30 minutes)
   - Update status page
   - Notify users of recovery
   - Document incident

## Testing

### Monthly Recovery Test

1. Restore backup to test environment
2. Verify all tables and data
3. Test application functionality
4. Document test results

### Quarterly DR Drill

1. Simulate complete database failure
2. Execute full recovery procedure
3. Measure actual RTO/RPO
4. Update procedures based on findings

## Security Considerations

### Encryption

- All backups should be encrypted using AES-256
- Encryption keys stored separately from backups
- Use different keys for different environments

### Access Control

- Backup files: 600 permissions (owner read/write only)
- Backup directory: 700 permissions
- S3 bucket: Private with versioning enabled
- IAM policies: Least privilege principle

### Compliance

- GDPR: Implement data retention policies
- HIPAA: Encrypt backups at rest and in transit
- SOC2: Maintain audit logs of backup/restore operations

## Troubleshooting

### Common Issues

1. **Backup fails with "permission denied"**
   - Check database user permissions
   - Verify file system permissions
   - Check SELinux/AppArmor policies

2. **Restore fails with "database in use"**
   - Terminate active connections
   - Stop application before restore
   - Use `--force` flag

3. **S3 upload fails**
   - Verify AWS credentials
   - Check S3 bucket permissions
   - Ensure network connectivity

4. **Backup verification fails**
   - Check for corruption during transfer
   - Verify pg_dump version compatibility
   - Check disk space

### Support

For assistance:
1. Check logs: `/var/log/gomailbox-backup.log`
2. Review PostgreSQL logs
3. Contact database administrator
4. Escalate to vendor support if needed