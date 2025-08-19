# GoMailbox - Mail Platform

A Go-based mail platform that provides REST API and web interface for email operations, using Dovecot as the mail server backend.

## Quick Start

```bash
# Start everything
make dev

# Access the application
open http://localhost:8080
```

## What This Is

GoMailbox is an orchestration layer that sits between users and Dovecot. It provides:
- Modern REST API for mail operations
- Web-based email interface
- User and domain management
- Mail sending and searching capabilities

The application **does not** implement mail protocols directly - all actual mail handling is done by Dovecot.

## Prerequisites

- Docker and Docker Compose
- Go 1.22+
- Make
- PostgreSQL client tools (for debugging)

## Development

### Starting the Application

```bash
# Full development environment
make dev

# Clean start (resets database)
make dev-clean

# Just Docker services
make docker-up

# Run tests
make test
```

### Accessing Services

- **Web Interface**: http://localhost:8080
- **API**: http://localhost:8080/api/v1/
- **Health Check**: http://localhost:8080/health/live
- **Metrics**: http://localhost:8080/metrics
- **MailHog** (dev mail): http://localhost:8025

### Test Credentials

In development, a test user is created:
- Email: `test@example.com`
- Password: `testpass123`

## Project Structure

```
gomailbox/
├── cmd/server/         # Application entry point
├── internal/           # Core application code
│   ├── api/           # HTTP handlers
│   ├── auth/          # Authentication
│   ├── storage/       # Database layer
│   └── mail/          # Mail operations
├── web/               # Frontend files
├── migrations/        # Database migrations
├── configs/           # Configuration files
└── scripts/           # Utility scripts
```

## API Overview

### Authentication
- `POST /api/v1/login` - User login
- `POST /api/v1/logout` - User logout
- `POST /api/v1/refresh` - Refresh JWT token

### Mail Operations
- `POST /api/v1/mail/send` - Send email
- `GET /api/v1/mail/search` - Search emails
- `GET /api/v1/mail/{uid}` - Get specific email

### Administration (API Key Required)
- Domain management endpoints
- User management endpoints
- Alias management endpoints

## Configuration

Configuration is handled via YAML files in `configs/`:
- `config.dev.yaml` - Development settings
- `config.prod.yaml` - Production settings

Environment variable: `GOMAILBOX_ENV` (defaults to "development")

## Security Features

- JWT authentication with httpOnly cookies
- Rate limiting on all endpoints
- CORS protection
- Content Security Policy headers
- API key authentication for admin endpoints
- Argon2id password hashing

## Database

PostgreSQL database with automated migrations:
- Migrations in `/migrations/*.sql`
- Applied automatically on startup
- Two roles: `dovecot_reader` (read-only), `app_writer` (full access)

## Docker Services

The `docker-compose.yml` includes:
- **postgres**: PostgreSQL database
- **dovecot**: Mail server
- **mailhog**: Development SMTP server

## Troubleshooting

### Check Service Status
```bash
docker-compose ps
docker-compose logs -f [service-name]
```

### Database Access
```bash
docker exec -it gomailbox-postgres psql -U postgres -d maildb
```

### Reset Everything
```bash
make dev-clean
```

## License

[License information to be added]