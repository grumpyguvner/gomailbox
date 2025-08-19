# GoMailbox - Go Mail Platform

A production-ready mail platform that leverages Dovecot for mail operations with a Go orchestration layer providing REST APIs and management capabilities.

## 🔒 Security Status

**All critical security vulnerabilities have been fixed.** The platform now includes:
- ✅ Secure password hashing with random salts
- ✅ Environment-based secrets management
- ✅ Configurable CORS with origin validation
- ✅ Database transaction support
- ✅ Comprehensive backup and recovery

See [SECURITY_IMPROVEMENTS.md](SECURITY_IMPROVEMENTS.md) for details.

## Architecture

GoMailbox follows a clean architecture pattern where:
- **Dovecot** handles all mail protocols (IMAP, LMTP, Submission)
- **Go Application** provides REST APIs and orchestration
- **PostgreSQL** stores user and domain data
- **MTA** (Postfix/others) handles mail routing

## Quick Start

### Prerequisites

- Go 1.21+
- PostgreSQL 14+
- Docker & Docker Compose
- Dovecot 2.3+

### Development Setup

1. **Clone the repository**
```bash
git clone https://github.com/yourdomain/gomailbox.git
cd gomailbox
```

2. **Set up environment variables**
```bash
cp .env.example .env
# Edit .env with your secure values
```

3. **Start dependencies**
```bash
make docker-up
```

4. **Run the application**
```bash
make run
```

### Production Deployment

1. **Generate secure secrets**
```bash
# Generate JWT secret (minimum 32 characters)
openssl rand -base64 32

# Generate API key
openssl rand -hex 32

# Generate database password
openssl rand -base64 24
```

2. **Configure environment**
```bash
export GOMAILBOX_JWT_SECRET="your-secure-jwt-secret"
export GOMAILBOX_DATABASE_PASSWORD="your-secure-db-password"
export GOMAILBOX_DOVECOT_API_KEY="your-secure-api-key"
export GOMAILBOX_CORS_ALLOWED_ORIGINS="https://mail.yourdomain.com"
```

3. **Set up database**
```bash
# Run migrations
psql -U postgres -d maildb -f migrations/001_initial_schema.up.sql
```

4. **Configure backups**
```bash
# Install backup scripts
sudo cp scripts/backup-database.sh /usr/local/bin/
sudo chmod +x /usr/local/bin/backup-database.sh

# Configure cron job
sudo crontab -e
# Add: 0 2 * * * /usr/local/bin/backup-database.sh
```

5. **Build and deploy**
```bash
# Build binary
go build -o bin/gomailbox cmd/server/main.go

# Run with systemd
sudo cp gomailbox.service /etc/systemd/system/
sudo systemctl enable gomailbox
sudo systemctl start gomailbox
```

## API Documentation

### Authentication
All API endpoints require JWT authentication except `/api/v1/login`.

```bash
# Login
curl -X POST http://localhost:8080/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password"}'

# Use token in subsequent requests
curl -H "Authorization: Bearer <token>" \
  http://localhost:8080/api/v1/users
```

### Core Endpoints

- **Auth**: `/api/v1/login`, `/api/v1/refresh`, `/api/v1/logout`
- **Domains**: CRUD operations on `/api/v1/domains`
- **Users**: CRUD operations on `/api/v1/users`
- **Aliases**: CRUD operations on `/api/v1/aliases`
- **Mail**: `/api/v1/send`, `/api/v1/messages/search`
- **Health**: `/health/live`, `/health/ready`
- **Metrics**: `/metrics` (Prometheus format)

## Configuration

Configuration is managed through environment variables and `configs/config.yaml`.

### Required Environment Variables

| Variable | Description | Example |
|----------|-------------|---------|
| `GOMAILBOX_JWT_SECRET` | JWT signing secret (min 32 chars) | `your-very-secure-secret-key` |
| `GOMAILBOX_DATABASE_PASSWORD` | PostgreSQL password | `secure-db-password` |
| `GOMAILBOX_DOVECOT_API_KEY` | Dovecot API authentication | `dovecot-api-key` |

### Optional Configuration

| Variable | Description | Default |
|----------|-------------|---------|
| `GOMAILBOX_SERVER_PORT` | API server port | `8080` |
| `GOMAILBOX_DATABASE_HOST` | PostgreSQL host | `localhost` |
| `GOMAILBOX_DATABASE_SSLMODE` | Database SSL mode | `require` |
| `GOMAILBOX_CORS_ALLOWED_ORIGINS` | CORS origins | `""` (localhost only) |

## Database Management

### Backup
```bash
# Manual backup
/usr/local/bin/backup-database.sh

# Restore from backup
/usr/local/bin/restore-database.sh latest
```

### Migrations
```bash
# Apply migrations
migrate -path migrations -database "postgres://user:pass@localhost/maildb" up

# Rollback
migrate -path migrations -database "postgres://user:pass@localhost/maildb" down 1
```

## Monitoring

### Health Checks
- **Liveness**: `/health/live` - Basic application health
- **Readiness**: `/health/ready` - Database and dependency checks

### Metrics
Prometheus metrics available at `/metrics`:
- Request rates and latencies
- Database connection pool stats
- Authentication attempts
- Rate limit violations

### Logging
Structured logging with zerolog:
```bash
# View logs
journalctl -u gomailbox -f

# Debug mode
GOMAILBOX_LOG_LEVEL=debug ./bin/gomailbox
```

## Security

### Production Checklist
- [ ] Generate strong secrets (32+ characters)
- [ ] Enable TLS/HTTPS
- [ ] Configure CORS allowed origins
- [ ] Set up database SSL
- [ ] Enable rate limiting
- [ ] Configure firewall rules
- [ ] Set up automated backups
- [ ] Enable audit logging
- [ ] Configure monitoring alerts
- [ ] Document incident response

See [PRODUCTION_READINESS_AUDIT.md](PRODUCTION_READINESS_AUDIT.md) for detailed analysis.

## Testing

```bash
# Run all tests
make test

# Run with coverage
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Integration tests
go test ./tests/integration -v

# E2E tests
go test ./tests/e2e -v
```

## Development

### Project Structure
```
gomailbox/
├── cmd/server/        # Application entrypoint
├── internal/          # Private application code
│   ├── api/          # HTTP handlers and middleware
│   ├── auth/         # Authentication service
│   ├── config/       # Configuration management
│   ├── storage/      # Database repositories
│   └── validation/   # Input validation
├── migrations/        # Database migrations
├── scripts/          # Operational scripts
├── configs/          # Configuration files
└── docs/            # Documentation
```

### Contributing
1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## Troubleshooting

### Common Issues

**Database connection failed**
- Check PostgreSQL is running
- Verify credentials in environment
- Check network connectivity

**Authentication errors**
- Ensure JWT_SECRET is set
- Check token expiration
- Verify CORS configuration

**Backup failures**
- Check disk space
- Verify database credentials
- Check S3 permissions (if using)

## Support

- Documentation: [docs/](docs/)
- Issues: [GitHub Issues](https://github.com/yourdomain/gomailbox/issues)
- Security: See [SECURITY_IMPROVEMENTS.md](SECURITY_IMPROVEMENTS.md)

## License

[Your License Here]

## Acknowledgments

- Dovecot team for the excellent mail server
- PostgreSQL for reliable data storage
- Go community for great libraries and tools