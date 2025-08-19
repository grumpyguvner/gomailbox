# Development Setup Guide

## Quick Start

The fastest way to start development:

```bash
make dev
```

This command will:
1. Start Docker containers (PostgreSQL, Dovecot, Mailhog)
2. Wait for services to be ready
3. Run the application in development mode with default secrets

## Development Environment

### Prerequisites

- Go 1.21+
- Docker & Docker Compose
- Make
- PostgreSQL client tools (optional, for debugging)

### Environment Variables

Development mode uses safe defaults when `GOMAILBOX_ENV=development` is set. No manual configuration required.

**Development defaults (auto-configured):**
- JWT Secret: Development default (32+ chars)
- Database Password: `app_pass`
- Dovecot API Key: Development default
- CORS: Localhost only

### Available Commands

```bash
# Start development environment
make dev

# Start fresh (reset database)
make dev-clean

# Stop Docker services
make docker-down

# View logs
docker-compose logs -f

# Run tests
make test
```

## First Time Setup

### 1. Clone and Setup

```bash
git clone https://github.com/yourdomain/gomailbox.git
cd gomailbox
```

### 2. Initialize Database

The first run will automatically create tables from migrations. If you need to apply additional migrations:

```bash
# Apply webhook tables migration
cat migrations/003_add_webhooks.sql | docker exec -i gomailbox-postgres psql -U postgres -d maildb

# Grant permissions
docker exec gomailbox-postgres psql -U postgres -d maildb -c "GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO app_writer; GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO app_writer;"
```

### 3. Start Development

```bash
make dev
```

You should see:
```
⚠️  WARNING: Running in development mode with default secrets. DO NOT use in production!
Starting HTTP server port=8080
```

### 4. Verify Setup

```bash
# Check health
curl http://localhost:8080/health/ready

# Should return:
{"status":"ready"}
```

## Development Workflow

### API Testing

The API runs on `http://localhost:8080`. Example requests:

```bash
# Create a domain
curl -X POST http://localhost:8080/api/v1/domains \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"name":"example.com","status":"active"}'

# List domains
curl http://localhost:8080/api/v1/domains \
  -H "Authorization: Bearer <token>"
```

### Database Access

```bash
# Connect to PostgreSQL
docker exec -it gomailbox-postgres psql -U postgres -d maildb

# View tables
\dt

# View users
SELECT * FROM users;
```

### Email Testing with Mailhog

Mailhog captures all outgoing emails in development:
- SMTP: `localhost:1025`
- Web UI: `http://localhost:8025`

### Logs and Debugging

```bash
# Application logs (when using make dev)
# Logs appear in terminal

# Docker service logs
docker-compose logs -f postgres
docker-compose logs -f dovecot
docker-compose logs -f mailhog

# Database queries
docker exec gomailbox-postgres psql -U postgres -d maildb -c "SELECT * FROM pg_stat_activity WHERE state != 'idle';"
```

## Common Issues

### Issue: "JWT_SECRET environment variable is required"

**Solution**: Ensure you're using `make dev` which sets `GOMAILBOX_ENV=development`

### Issue: "relation webhook_events does not exist"

**Solution**: Apply the webhook migration:
```bash
cat migrations/003_add_webhooks.sql | docker exec -i gomailbox-postgres psql -U postgres -d maildb
```

### Issue: "permission denied for table webhook_events"

**Solution**: Grant permissions:
```bash
docker exec gomailbox-postgres psql -U postgres -d maildb -c "GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO app_writer;"
```

### Issue: Port 8080 already in use

**Solution**: Stop the conflicting service or change the port:
```bash
GOMAILBOX_SERVER_PORT=8081 make dev
```

### Issue: Docker containers not starting

**Solution**: Reset and restart:
```bash
make dev-clean
```

## Configuration Files

### Development Config (`configs/config.dev.yaml`)

Automatically loaded when `GOMAILBOX_ENV=development`. Contains safe defaults for local development.

### Environment File (`.env.development`)

Optional file for overriding development defaults:

```bash
# Create from example
cp .env.example .env.development

# Edit as needed
vim .env.development
```

## Testing

### Unit Tests

```bash
# Run all tests
go test ./...

# Run with coverage
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### Integration Tests

```bash
# Requires running services
make dev

# In another terminal
go test ./tests/integration -v
```

### Manual API Testing

Use the provided test HTML file:
1. Start dev server: `make dev`
2. Open browser: `http://localhost:8080/test.html`
3. Test API endpoints interactively

## Security Notes

⚠️ **Development mode uses default secrets that are NOT secure!**

- Never use development mode in production
- Never commit `.env` files with real secrets
- Always use environment variables for production secrets
- Development mode is automatically detected by:
  - `GOMAILBOX_ENV=development`
  - `GO_ENV=development`
  - `development_mode: true` in config

## IDE Setup

### VS Code

Install recommended extensions:
- Go extension
- Docker extension
- PostgreSQL extension

### GoLand

Configure run configuration:
1. Edit Configurations → Go Build
2. Environment: `GOMAILBOX_ENV=development`
3. Working directory: Project root

## Tips for Productivity

1. **Hot Reload**: Use `air` for auto-reload:
   ```bash
   go install github.com/cosmtrek/air@latest
   air -c .air.toml
   ```

2. **Database GUI**: Use pgAdmin or DBeaver to explore database

3. **API Testing**: Use Postman or Insomnia with the API collection

4. **Git Hooks**: Set up pre-commit hooks:
   ```bash
   cp scripts/pre-commit .git/hooks/
   chmod +x .git/hooks/pre-commit
   ```

## Next Steps

1. Review the [API Documentation](api-docs.md)
2. Read the [Architecture Guide](../developer-handover-mail-platform.md)
3. Check [Security Guidelines](../SECURITY_IMPROVEMENTS.md)
4. See [Production Setup](../PRODUCTION_READINESS_AUDIT.md) for deployment