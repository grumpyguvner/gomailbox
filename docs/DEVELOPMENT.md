# Development Guide

## Setting Up Development Environment

### Prerequisites

1. **Install Required Software**:
   - Go 1.22 or higher
   - Docker and Docker Compose
   - Make
   - Git
   - PostgreSQL client (psql) for debugging

2. **Clone the Repository**:
   ```bash
   git clone <repository-url>
   cd gomailbox
   ```

3. **Start Development Environment**:
   ```bash
   make dev
   ```

## Development Workflow

### Starting Fresh
```bash
# Clean everything and start fresh
make dev-clean

# This will:
# 1. Stop and remove all containers
# 2. Delete volumes (database data)
# 3. Recreate containers
# 4. Run migrations
# 5. Start the application
```

### Daily Development
```bash
# Start services
make dev

# Run tests
make test

# Check logs
docker-compose logs -f

# Stop services
make docker-down
```

### Database Operations

#### Access Database
```bash
# Connect to PostgreSQL
docker exec -it gomailbox-postgres psql -U postgres -d maildb

# Common queries
\dt                  -- List tables
\d+ users_view      -- Describe view
SELECT * FROM users; -- Query data
```

#### Run Migrations
```bash
# Migrations run automatically on startup
# Manual migration:
docker exec gomailbox-postgres psql -U postgres -d maildb -f /migrations/001_initial_schema.sql
```

### Testing

#### Run All Tests
```bash
make test
```

#### Run Specific Tests
```bash
go test ./internal/api -v
go test ./internal/auth -v -run TestLogin
```

#### E2E Testing
```bash
go test ./test/e2e -v
```

### Debugging

#### Application Logs
```bash
# All services
docker-compose logs -f

# Specific service
docker-compose logs -f postgres
docker-compose logs -f dovecot

# Application logs (if running locally)
./scripts/run-dev.sh
```

#### Debug Mode
Set environment variable:
```bash
export GOMAILBOX_DEBUG=true
make dev
```

#### Common Issues

**Port Already in Use**:
```bash
# Find process using port 8080
lsof -i :8080

# Kill process
kill -9 <PID>
```

**Database Connection Failed**:
```bash
# Check PostgreSQL is running
docker-compose ps

# Restart PostgreSQL
docker-compose restart postgres
```

**Permission Denied**:
```bash
# Fix script permissions
chmod +x scripts/*.sh
```

## Code Organization

### Adding a New Feature

1. **Define the Model** (`internal/models/`)
   ```go
   type Feature struct {
       ID        int       `json:"id"`
       Name      string    `json:"name"`
       CreatedAt time.Time `json:"created_at"`
   }
   ```

2. **Create Database Migration** (`migrations/`)
   ```sql
   -- 00X_add_feature.sql
   CREATE TABLE features (
       id SERIAL PRIMARY KEY,
       name VARCHAR(255) NOT NULL,
       created_at TIMESTAMP DEFAULT NOW()
   );
   ```

3. **Implement Repository** (`internal/storage/`)
   ```go
   type FeatureRepository struct {
       db *PostgresDB
   }
   
   func (r *FeatureRepository) Create(ctx context.Context, f *Feature) error {
       // Implementation
   }
   ```

4. **Add Service Layer** (`internal/services/`)
   ```go
   type FeatureService struct {
       repo *storage.FeatureRepository
   }
   ```

5. **Create Handler** (`internal/api/`)
   ```go
   func (h *Handler) CreateFeature(c *gin.Context) {
       // Handle request
   }
   ```

6. **Add Route** (`internal/api/routes.go`)
   ```go
   api.POST("/features", h.CreateFeature)
   ```

7. **Write Tests**
   ```go
   func TestCreateFeature(t *testing.T) {
       // Test implementation
   }
   ```

### Code Style Guidelines

#### Go Code
- Use `gofmt` for formatting
- Follow [Effective Go](https://golang.org/doc/effective_go.html)
- Write tests for all new functions
- Use meaningful variable names
- Add comments for exported functions

#### SQL
- Use uppercase for SQL keywords
- Indent complex queries
- Add comments for complex logic
- Use meaningful table and column names

#### JavaScript
- Use modern ES6+ syntax
- Avoid global variables
- Handle errors properly
- Use async/await for promises

## Configuration

### Development Configuration
Located in `configs/config.dev.yaml`:
```yaml
server:
  port: 8080
  mode: debug

database:
  host: localhost
  port: 5432
  name: maildb
  user: postgres
  password: postgres

jwt:
  secret: development-secret
  expiry: 24h
```

### Environment Variables
```bash
# Core settings
GOMAILBOX_ENV=development
GOMAILBOX_CONFIG_PATH=./configs

# Database
DB_HOST=localhost
DB_PORT=5432
DB_NAME=maildb
DB_USER=postgres
DB_PASSWORD=postgres

# JWT
JWT_SECRET=your-secret-key

# API Keys
ADMIN_API_KEY=admin-key
```

## Tools and Scripts

### Utility Scripts

#### Create Test User
```bash
go run scripts/create_test_user.go
```

#### Generate Password Hash
```bash
go run scripts/hash_password.go -p "password123"
```

#### Database Backup
```bash
./scripts/backup-db.sh
```

### Makefile Targets

```bash
make help         # Show all targets
make dev          # Start development
make test         # Run tests
make build        # Build binary
make docker-up    # Start Docker services
make docker-down  # Stop Docker services
make dev-clean    # Clean start
make lint         # Run linter
```

## Performance Profiling

### Enable Profiling
```go
import _ "net/http/pprof"

// In main.go
go func() {
    log.Println(http.ListenAndServe("localhost:6060", nil))
}()
```

### CPU Profile
```bash
go tool pprof http://localhost:6060/debug/pprof/profile
```

### Memory Profile
```bash
go tool pprof http://localhost:6060/debug/pprof/heap
```

## Security Considerations

### Development vs Production

**Development** allows:
- Hardcoded secrets (with warnings)
- Debug logging
- Relaxed CORS
- Test endpoints

**Production** requires:
- Environment variables for secrets
- Structured logging only
- Strict CORS
- No test endpoints

### Testing Security

```bash
# Test rate limiting
for i in {1..10}; do
  curl -X POST http://localhost:8080/api/v1/login \
    -H "Content-Type: application/json" \
    -d '{"email":"test@example.com","password":"wrong"}'
done

# Test authentication
curl -X GET http://localhost:8080/api/v1/mail/search \
  -H "Cookie: jwt_token=invalid"
```

## Troubleshooting

### Common Problems

**Application won't start**:
- Check all ports are free
- Verify Docker is running
- Check database is accessible

**Authentication failures**:
- Verify JWT secret is consistent
- Check cookie settings
- Confirm user exists in database

**Mail not sending**:
- Check Dovecot is running
- Verify SMTP settings
- Check MailHog interface

**Database errors**:
- Run migrations manually
- Check connection settings
- Verify PostgreSQL is running

### Getting Help

1. Check logs first
2. Review existing issues
3. Ask in development chat
4. Create detailed bug report

## Contributing

### Before Submitting

1. Run all tests
2. Update documentation
3. Follow code style
4. Add tests for new features
5. Update CHANGELOG

### Pull Request Process

1. Create feature branch
2. Make changes
3. Run tests locally
4. Submit PR with description
5. Address review comments
6. Merge after approval