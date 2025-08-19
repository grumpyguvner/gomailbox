# Architecture Documentation

## System Overview

GoMailbox follows a layered architecture where the Go application serves as an orchestration layer between users and the Dovecot mail server. The system is designed to minimize custom code by leveraging Dovecot's mature mail handling capabilities.

## Architecture Principles

1. **Dovecot-Centric**: All mail protocol operations are handled by Dovecot
2. **API-First**: REST API drives all functionality
3. **Security by Default**: Multiple security layers at every level
4. **Stateless Design**: JWT tokens for authentication, no server-side sessions
5. **Clean Separation**: Clear boundaries between layers

## System Components

### 1. Go Application (Orchestration Layer)

The Go application provides:
- REST API endpoints
- Authentication and authorization
- Data validation and transformation
- JSON to RFC5322 conversion
- Database management
- Web interface serving

### 2. Dovecot (Mail Server)

Dovecot handles:
- IMAP protocol (mail retrieval)
- LMTP protocol (mail delivery)
- Submission protocol (mail sending)
- Mail storage (mdbox format)
- User authentication (via PostgreSQL)

### 3. PostgreSQL (Data Store)

Database responsibilities:
- User account data
- Domain configuration
- Aliases and forwarding
- Delivery status tracking
- Webhook configurations

### 4. External MTA

The Mail Transfer Agent (Postfix or similar):
- Receives mail on port 25
- Routes to Dovecot LMTP
- Handles outbound delivery
- Queue management

## Data Flow

### Mail Sending Flow
```
User → Web UI → REST API → RFC5322 Builder → Dovecot Submission → MTA → Internet
                    ↓
              Save to Sent Folder
```

### Mail Receiving Flow
```
Internet → MTA (port 25) → Dovecot LMTP → mdbox storage → IMAP → User
                                ↓
                          Delivery Status DB
```

### Authentication Flow
```
Login Request → Validate Credentials → Generate JWT → Set httpOnly Cookie
                        ↓
                  Check PostgreSQL
```

## Package Structure

### `/internal/api`
HTTP handlers and routing:
- `routes.go` - Route definitions
- `*_handler.go` - Request handlers
- `middleware.go` - Authentication, rate limiting
- `page_handler.go` - HTML page serving

### `/internal/auth`
Authentication service:
- JWT token generation and validation
- Password hashing (Argon2id)
- Session management

### `/internal/storage`
Database access layer:
- Repository pattern implementation
- PostgreSQL connection management
- Transaction support

### `/internal/mail`
Mail operations:
- RFC5322 message building
- MIME multipart construction
- Header formatting

### `/internal/dovecot`
Dovecot integration:
- HTTP API client
- Doveadm wrapper
- Search operations

### `/internal/models`
Data structures:
- Domain entities
- Request/Response DTOs
- Database models

## Security Architecture

### Authentication
- JWT tokens with 24-hour expiration
- Stored in httpOnly, Secure, SameSite cookies
- No client-side token access

### Authorization
- User-level access control
- API key authentication for admin endpoints
- Domain-based isolation

### Transport Security
- TLS enforcement in production
- Strict-Transport-Security headers
- Certificate validation

### Application Security
- Rate limiting per IP and user
- CORS with explicit whitelist
- Content Security Policy
- XSS and CSRF protection

## Database Schema

### Core Tables
```sql
domains
├── id (PK)
├── name (unique)
└── status

users
├── id (PK)
├── domain_id (FK)
├── username
├── password_hash
└── quota_bytes

aliases
├── id (PK)
├── domain_id (FK)
├── source
└── destination

delivery_status
├── id (PK)
├── message_id
├── recipient
├── status
└── timestamp
```

### Views
```sql
users_view
├── Computed email field (username || '@' || domain.name)
└── Joins users with domains
```

## Deployment Architecture

### Development
```
Docker Compose
├── Go Application (host)
├── PostgreSQL (container)
├── Dovecot (container)
└── MailHog (container)
```

### Production
```
Kubernetes/VM
├── Go Application (pods/instances)
├── PostgreSQL (managed/RDS)
├── Dovecot (dedicated server)
└── External MTA (managed)
```

## Configuration Management

### Environment-Based
- `GOMAILBOX_ENV`: development, staging, production
- Config files in `/configs/`
- Environment variable overrides

### Secrets Management
- JWT secret from environment
- Database credentials from environment
- API keys from environment
- No hardcoded secrets in production

## Monitoring and Observability

### Health Checks
- `/health/live` - Liveness probe
- `/health/ready` - Readiness probe
- Database connectivity checks

### Metrics
- Prometheus-compatible `/metrics`
- Request duration histograms
- Error rate counters
- Active connection gauges

### Logging
- Structured JSON logging
- Correlation IDs for request tracing
- Error stack traces in development
- Log levels: debug, info, warn, error

## Scalability Considerations

### Horizontal Scaling
- Stateless application design
- Shared PostgreSQL backend
- Load balancer compatible

### Performance Optimizations
- Connection pooling
- Rate limiting
- Efficient database queries
- Caching headers for static assets

## Disaster Recovery

### Backup Strategy
- Automated PostgreSQL backups
- Dovecot mail storage backups
- Configuration backups
- Encrypted off-site storage

### Recovery Procedures
- Database restoration scripts
- Mail storage recovery
- Configuration redeployment
- DNS failover support