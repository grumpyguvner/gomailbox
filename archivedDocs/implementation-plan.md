# Go Mail Platform Implementation Plan

## Overview
Build a complete mail platform leveraging Dovecot for all mail operations with minimal custom code. The Go application serves as an orchestration layer and BFF API.

## Architecture Principles
- **Dovecot**: Handles ALL mail protocols (IMAP, LMTP, Submission), storage, and user authentication
- **MTA**: Knows domains only, no user knowledge (completely abstracted from Go app)
- **Go App**: Orchestration, API layer, JSON→RFC5322 conversion, static file serving
- **Postgres**: Shared database for users/domains/aliases (Dovecot reads, Go app writes)

## Implementation Phases

### Phase 1: Foundation (Week 1-2)

#### Development Environment Setup
- [x] Initialize Go module with dependencies (gin/echo, pgx, etc.)
- [x] Create Docker compose configuration for local development
  - [x] Postgres container with initialization scripts
  - [x] Dovecot container with base configuration
  - [x] Optional: MailHog/MailCatcher for testing
- [x] Set up project directory structure:
  ```
  /cmd/server         - Main application entry point
  /internal/api       - REST API handlers
  /internal/auth      - Authentication logic
  /internal/dovecot   - Doveadm HTTP client
  /internal/mail      - Mail composition/RFC5322
  /internal/models    - Domain models
  /internal/storage   - Database repositories
  /migrations         - SQL migration files
  /configs            - Configuration templates
  /web               - SPA static files
  ```

#### Database Layer
- [x] Create initial schema migration for:
  - [x] domains table
  - [x] users table with Dovecot-compatible fields
  - [x] aliases table
  - [x] delivery_status table
- [x] Implement database connection pooling with pgx
- [x] Create separate DB roles:
  - [x] `dovecot_reader` - read-only for Dovecot
  - [x] `app_writer` - read-write for Go app
- [x] Build migration runner using golang-migrate

#### Dovecot Provisioning
- [x] Create Dovecot configuration generator
  - [x] Template for dovecot.conf
  - [x] Template for auth-sql.conf.ext
  - [x] Template for dovecot-sql.conf.ext
  - [x] doveadm HTTP configuration with API key
- [x] Build provisioner script that:
  - [x] Creates vmail user/group
  - [x] Sets up directory structure (/var/vmail)
  - [x] Writes configuration files
  - [x] Initializes special-use mailboxes
- [x] Implement doveadm HTTP client wrapper
  - [x] Authentication with API key
  - [x] Command execution methods
  - [x] Response parsing

### Phase 2: Core APIs (Week 3-4)

#### Domain & User Management
- [x] Implement domain models and repository
- [x] Create domain REST endpoints:
  - [x] POST /api/domains - Create domain
  - [x] GET /api/domains - List domains
  - [x] GET /api/domains/{id} - Get domain
  - [x] PUT /api/domains/{id} - Update domain status
  - [x] DELETE /api/domains/{id} - Delete domain
- [x] Implement user models and repository
- [x] Create user REST endpoints:
  - [x] POST /api/users - Create user with password hashing
  - [x] GET /api/users - List users (paginated)
  - [x] GET /api/users/{id} - Get user details
  - [x] PUT /api/users/{id} - Update user (quota, status)
  - [x] DELETE /api/users/{id} - Delete user
- [x] Implement password hashing (ARGON2ID for Dovecot compatibility)
- [x] Add automatic special-use mailbox creation on user creation

#### Authentication System
- [x] Implement authentication against Dovecot
  - [x] Option 1: Direct password verification using same hash
  - [ ] Option 2: SASL proxy through Dovecot
- [x] Create JWT session management for SPA
  - [x] Login endpoint
  - [ ] Refresh token endpoint
  - [ ] Logout endpoint
- [x] Build authentication middleware
- [x] Implement service-to-Dovecot auth (API key for doveadm)

#### Alias Management
- [x] Implement alias models and repository
- [x] Create alias REST endpoints:
  - [x] POST /api/aliases - Create alias
  - [x] GET /api/aliases - List aliases (by domain)
  - [x] DELETE /api/aliases/{id} - Delete alias
- [x] Add validation for alias destinations
- [x] Implement loop detection for alias chains

### Phase 3: Mail Operations (Week 5-6)

#### Message Composition
- [x] Build JSON-to-RFC5322 converter:
  - [x] Plain text message generation
  - [x] HTML with text alternative (multipart/alternative)
  - [x] Attachment handling (multipart/mixed)
  - [x] Custom header support
- [x] Implement MIME encoding:
  - [x] Base64 for attachments
  - [x] Quoted-printable for text
  - [x] Proper Content-Type headers
- [x] Add Message-ID generation
- [x] Add Date header in RFC2822 format
- [x] Implement address sanitization for From/To/Cc/Bcc

#### Send Functionality
- [x] Implement /api/send endpoint:
  - [x] Accept JSON payload
  - [x] Build RFC5322 message
  - [x] Save to Sent via doveadm
  - [x] Submit to Dovecot Submission (port 587)
- [x] Create delivery status tracking:
  - [x] Generate queue_id
  - [x] Store in delivery_status table
  - [x] Return 202 Accepted with tracking info
- [x] Implement /api/send/status/{queue_id} endpoint
- [x] Add retry logic with exponential backoff
- [ ] Build webhook system for delivery events (optional)
- [ ] Implement cleanup job for old delivery records

#### Search & Mailbox Management
- [x] Create mailbox management endpoints:
  - [x] POST /api/mailboxes - Create mailbox
  - [x] GET /api/mailboxes - List mailboxes
  - [x] DELETE /api/mailboxes - Delete mailbox
- [x] Implement search via doveadm HTTP:
  - [x] GET /api/messages/search
  - [x] Query parser for search syntax
  - [x] UID batch fetching
  - [x] Response formatting with snippets
- [x] Add message fetching endpoints:
  - [x] GET /api/messages/{uid} - Get single message
  - [x] GET /api/messages/{uid}/raw - Get raw RFC5322
- [x] Implement quota management:
  - [x] GET /api/quota/{user}
  - [x] POST /api/quota/recalc

### Phase 4: Integration & Polish (Week 7-8)

#### Webmail SPA Support
- [x] Set up static file serving:
  - [x] Mount /webmail/* route
  - [x] Implement SPA fallback routing
  - [ ] Add cache headers for assets
- [x] Create BFF middleware:
  - [x] CORS configuration
  - [x] Request/response logging
  - [x] Error handling
- [ ] Add Server-Sent Events (SSE) support for real-time updates:
  - [ ] New mail notifications
  - [ ] Quota updates
  - [ ] Delivery status updates

#### Webmail SPA Implementation
- [x] Created complete JamStack SPA webmail interface:
  - [x] Login screen with demo mode fallback
  - [x] Sidebar navigation (Inbox, Sent, Drafts, Trash)
  - [x] Message list view with read/unread status
  - [x] Message reading view with reply/forward actions
  - [x] Compose email functionality
  - [x] Search functionality
  - [x] Folder switching
  - [x] Vanilla JavaScript (no frameworks)
  - [x] Tailwind CSS styling
  - [x] Font Awesome icons

#### Security Implementation
- [x] Configure TLS for all endpoints:
  - [x] Generate/load certificates
  - [x] Enforce HTTPS redirect
  - [x] Set secure headers
- [x] Implement rate limiting:
  - [x] Per-user limits on /api/send
  - [x] Global API rate limits
  - [x] Login attempt throttling
- [x] Add input validation:
  - [x] Email address validation
  - [x] Domain validation
  - [x] Size limits on attachments
- [ ] Implement API key authentication for admin endpoints
- [ ] Add CSRF protection for web endpoints

#### Performance Optimization
- [ ] Apply Dovecot tuning parameters from handover doc
- [ ] Implement connection pooling:
  - [ ] Database connections
  - [ ] SMTP connections for submission
- [ ] Add caching layer:
  - [ ] User authentication cache
  - [ ] Domain lookup cache
  - [ ] Search results cache (short TTL)
- [ ] Optimize database queries:
  - [ ] Add proper indexes
  - [ ] Use prepared statements
  - [ ] Batch operations where possible

### Phase 5: Production Readiness (Week 9-10)

#### Monitoring & Observability
- [x] Add Prometheus metrics:
  - [x] API request counts and latencies
  - [x] Mail submission metrics
  - [x] Queue depths
  - [x] Error rates
- [x] Implement structured logging:
  - [x] JSON format
  - [x] Correlation IDs
  - [x] Log levels
- [x] Add health check endpoints:
  - [x] /health/live - Liveness probe
  - [x] /health/ready - Readiness probe
  - [x] /metrics - Prometheus endpoint
- [ ] Set up OpenTelemetry tracing (optional):
  - [ ] Trace /api/send workflow
  - [ ] Database query tracing
  - [ ] External service calls

#### Testing
- [x] Write unit tests:
  - [x] RFC5322 message builder
  - [x] Password hashing
  - [x] Domain models
  - [x] Repositories (integration tests with test database)
- [x] Create integration tests:
  - [x] API endpoint tests
  - [x] Database operations
  - [x] Doveadm HTTP client
- [x] Implement end-to-end tests:
  - [x] Complete mail send flow
  - [x] User creation to mailbox access
  - [x] Search functionality
- [ ] Add load testing:
  - [ ] Concurrent user simulations
  - [ ] Bulk mail sending
  - [ ] Search performance

#### Documentation
- [ ] Write API documentation:
  - [ ] OpenAPI/Swagger spec
  - [ ] Authentication guide
  - [ ] Example requests/responses
- [ ] Create operations documentation:
  - [ ] Deployment guide
  - [ ] Configuration reference
  - [ ] Troubleshooting guide
- [ ] Add developer documentation:
  - [ ] Architecture overview
  - [ ] Contributing guidelines
  - [ ] Local development setup

#### Deployment
- [ ] Create Docker images:
  - [ ] Multi-stage build for Go app
  - [ ] Minimize image size
  - [ ] Non-root user
- [ ] Write docker-compose for single-host deployment
- [ ] Create Kubernetes manifests (optional):
  - [ ] Deployment configurations
  - [ ] Service definitions
  - [ ] ConfigMaps and Secrets
  - [ ] Ingress configuration
- [ ] Set up CI/CD pipeline:
  - [ ] Automated testing
  - [ ] Image building
  - [ ] Security scanning
  - [ ] Deployment automation
- [ ] Implement backup procedures:
  - [ ] Database backup scripts
  - [ ] Mail storage backup (/var/vmail)
  - [ ] Configuration backup
  - [ ] Restore testing

## Test Checklist (from handover doc)

- [ ] Provision system successfully
- [ ] Create domain and user via API
- [ ] Verify special-use mailboxes created
- [ ] Send mail via API and verify in Sent folder
- [ ] Test MUA submission on port 587
- [ ] Search messages and verify results
- [ ] Test quota enforcement
- [ ] Verify delivery status tracking
- [ ] Test alias resolution
- [ ] Performance benchmarks meet requirements

## Success Criteria

- Minimal custom mail handling code (leverage Dovecot)
- All mail operations go through Dovecot
- MTA remains completely user-agnostic
- Clean API for SPA consumption
- Production-ready monitoring and observability
- Comprehensive test coverage
- Clear documentation for operations and development