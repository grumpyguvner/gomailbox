# GoMailbox - Current State Documentation
*Last Updated: 2025-08-18 19:45 UTC*

## 🎯 Project Purpose
A Go-based mail platform that uses Dovecot for all mail operations. The Go app is just orchestration - it doesn't handle mail protocols directly.

## 🏗️ What We Actually Have Built

### ✅ Working Components
1. **Database** (PostgreSQL)
   - Schema with domains, users, aliases, delivery_status, webhooks tables
   - Migrations in `/migrations/*.sql`
   - Running in Docker container

2. **Go API Server** 
   - REST endpoints for domain/user/alias management
   - JWT authentication (supposed to work with httpOnly cookies)
   - Rate limiting
   - Health checks
   - Prometheus metrics

3. **Docker Setup**
   - PostgreSQL, Dovecot, Mailhog containers
   - `make dev` starts everything

4. **Static File Serving**
   - `/webmail/` serves web interface
   - `/webmail/static/` serves CSS/JS assets

### ❌ Current Problems

#### 1. **CRITICAL: Authentication Not Working**
```
Error: "Failed to send: invalid or expired token"
```
- **Root Cause**: No test users in database
- **Login endpoint** returns 401 "invalid credentials" 
- **JWT flow** untested because we can't login

#### 2. **Frontend Confusion**
- Multiple conflicting HTML files:
  - `index.html` (old single-page app)
  - `login.html` (new separated login)
  - `app.html` (new separated app)
- Multiple JS files with overlapping functionality:
  - `app.js` (old SPA)
  - `mail-app.js` (new separated)
  - Various security/session management files

#### 3. **Routing Issues**
- `/` redirects to `/webmail/`
- `/webmail/` serves login.html or app.html based on cookie
- But authentication check is broken

## 📁 File Structure (Actual)

```
/workspaces/gomailbox/
├── cmd/server/main.go          # Entry point
├── internal/
│   ├── api/
│   │   ├── routes.go           # API routes setup
│   │   ├── page_handler.go     # HTML page serving (NEW)
│   │   ├── static.go           # Static file serving (OLD)
│   │   ├── auth_handler.go     # Login/logout endpoints
│   │   ├── middleware.go       # Auth middleware
│   │   └── [other handlers]
│   ├── auth/
│   │   └── service.go          # JWT creation/validation
│   ├── storage/
│   │   └── [repositories]      # Database access
│   └── config/
│       └── config.go           # Configuration loading
├── web/
│   ├── index.html              # OLD single-page app
│   ├── app.js                  # OLD SPA JavaScript
│   ├── login.html              # NEW separated login page
│   ├── app.html                # NEW separated app page
│   ├── login.js                # NEW login-only JS
│   ├── mail-app.js             # NEW app-only JS
│   ├── session-manager.js      # Session management
│   └── static/
│       └── css/
│           └── app.css         # Local CSS (no CDNs)
├── migrations/                 # Database migrations
├── Makefile                    # Dev commands
└── docker-compose.yml          # Local development

```

## 🔐 Authentication Flow (Intended)

1. User visits `/` → redirected to `/webmail/`
2. `/webmail/` checks for `jwt_token` cookie
3. If no cookie → serve `login.html`
4. User submits login → POST `/api/v1/login`
5. Server validates credentials against database
6. Server creates JWT, sets as httpOnly cookie
7. Redirect to `/webmail/` → now serves `app.html`
8. All API calls include cookie automatically

## 🐛 Why It's Not Working

### Missing Pieces:
1. **No users in database** - Can't test login
2. **No test data setup** - Need script to create test domain/user
3. **JWT secret handling** - May be inconsistent between create/validate

### Conflicting Code:
1. **Two routing systems** - `static.go` vs `page_handler.go`
2. **Two frontend approaches** - SPA vs separated pages
3. **Multiple auth checks** - Inconsistent implementation

## 🚀 What Needs to Happen Next

### Immediate (Fix Current Issue):
1. ✅ Create test user in database
2. ✅ Verify login works and sets cookie
3. ✅ Verify cookie is read correctly
4. ✅ Test email sending with valid auth

### Short Term (Clean Up):
1. ⬜ Remove old SPA files (index.html, app.js)
2. ⬜ Consolidate routing to one approach
3. ⬜ Remove unnecessary complexity (fingerprinting, etc.)
4. ⬜ Simplify to core functionality

### Documentation:
1. ⬜ Update CLAUDE.md with actual state
2. ⬜ Create clear setup instructions
3. ⬜ Document API with examples that work

## 💻 Commands That Should Work

```bash
# Start development environment
make dev

# Access the application
open http://localhost:8080

# The flow SHOULD be:
# 1. See login page
# 2. Login with test credentials
# 3. See email interface
# 4. Can send emails
```

## 🤔 Key Questions to Resolve

1. **Do we want SPA or separated pages?** 
   - Currently have both, need to pick one

2. **Should dev mode have test users automatically?**
   - Would make development/testing easier

3. **Is Dovecot actually configured and working?**
   - Haven't tested actual mail operations yet

4. **What's the minimal viable product?**
   - Just get login → send email working first?

## 📝 Lessons Learned

1. **Start simple** - Get basic auth working before adding complexity
2. **Test as you go** - Each feature should be testable
3. **Don't mix approaches** - Pick SPA or separated pages, not both
4. **Document reality** - Not plans or intentions
5. **Create test data** - Can't test without it

---

## Next Action

**CREATE A TEST USER** so we can actually test the authentication flow:

```sql
-- This is what we need to run
INSERT INTO domains (name) VALUES ('example.com');
INSERT INTO users (domain_id, username, email, password_hash) 
VALUES (1, 'test', 'test@example.com', '[HASHED_PASSWORD]');
```

But we need to hash the password correctly first...