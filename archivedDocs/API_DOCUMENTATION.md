# API Documentation

## Authentication

The API uses JWT-based authentication with httpOnly cookies for browser clients and Bearer tokens for API clients.

### Cookie-Based Authentication (Browser/SPA)

#### Login
```http
POST /api/v1/login
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "password123"
}
```

**Response:**
```json
{
  "message": "Login successful",
  "email": "user@example.com"
}
```

The JWT token is set as an httpOnly cookie:
- **Cookie Name:** `jwt_token`
- **Flags:** `httpOnly`, `SameSite=Strict` (Lax in dev), `Secure` (in production)
- **Expiry:** 24 hours

#### Authenticated Requests

For browser clients, include credentials in fetch:
```javascript
fetch('/api/v1/domains', {
  credentials: 'include'  // Automatically includes cookies
})
```

#### Logout
```http
POST /api/v1/logout
```
Clears the JWT cookie.

### Bearer Token Authentication (API Clients)

For non-browser clients, use the Authorization header:

```http
GET /api/v1/domains
Authorization: Bearer <jwt_token>
```

## Security Features

1. **httpOnly Cookies**: JWT tokens cannot be accessed by JavaScript, preventing XSS attacks
2. **SameSite Protection**: Prevents CSRF attacks without needing separate CSRF tokens
3. **Secure Flag**: In production, cookies only sent over HTTPS
4. **Argon2id Hashing**: Passwords hashed with memory-hard algorithm
5. **Rate Limiting**: 
   - Login: 5 attempts/minute per IP
   - API: 100 requests/minute per user
   - Send: 10 emails/minute per user

## API Endpoints

### Authentication

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| POST | `/api/v1/login` | Login with email/password | No |
| POST | `/api/v1/logout` | Clear session | Yes |
| POST | `/api/v1/refresh` | Refresh JWT token | Yes |

### Domain Management

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| GET | `/api/v1/domains` | List all domains | Yes |
| POST | `/api/v1/domains` | Create new domain | Yes |
| GET | `/api/v1/domains/:id` | Get domain details | Yes |
| PUT | `/api/v1/domains/:id` | Update domain | Yes |
| DELETE | `/api/v1/domains/:id` | Delete domain | Yes |

### User Management

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| GET | `/api/v1/users` | List all users | Yes |
| POST | `/api/v1/users` | Create new user | Yes |
| GET | `/api/v1/users/:id` | Get user details | Yes |
| PUT | `/api/v1/users/:id` | Update user | Yes |
| DELETE | `/api/v1/users/:id` | Delete user | Yes |

### Email Operations

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| POST | `/api/v1/send` | Send email | Yes |
| GET | `/api/v1/send/status/:queue_id` | Get delivery status | Yes |
| GET | `/api/v1/messages/search` | Search messages | Yes |
| GET | `/api/v1/messages/:uid` | Get message details | Yes |
| GET | `/api/v1/messages/:uid/raw` | Get raw message | Yes |

### Alias Management

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| GET | `/api/v1/aliases` | List all aliases | Yes |
| POST | `/api/v1/aliases` | Create new alias | Yes |
| GET | `/api/v1/aliases/:id` | Get alias details | Yes |
| PUT | `/api/v1/aliases/:id` | Update alias | Yes |
| DELETE | `/api/v1/aliases/:id` | Delete alias | Yes |

### Mailbox Operations

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| GET | `/api/v1/mailboxes` | List mailboxes | Yes |
| POST | `/api/v1/mailboxes` | Create mailbox | Yes |
| DELETE | `/api/v1/mailboxes` | Delete mailbox | Yes |

### Quota Management

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| GET | `/api/v1/quota/:user` | Get user quota | Yes |
| POST | `/api/v1/quota/recalc` | Recalculate quota | Yes |

### Webhooks

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| GET | `/api/v1/webhooks` | List webhooks | Yes |
| POST | `/api/v1/webhooks` | Create webhook | Yes |
| GET | `/api/v1/webhooks/:id` | Get webhook details | Yes |
| PUT | `/api/v1/webhooks/:id` | Update webhook | Yes |
| DELETE | `/api/v1/webhooks/:id` | Delete webhook | Yes |
| POST | `/api/v1/webhooks/:id/test` | Test webhook | Yes |

### Health & Monitoring

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| GET | `/health/live` | Liveness check | No |
| GET | `/health/ready` | Readiness check | No |
| GET | `/metrics` | Prometheus metrics | No |

## Development vs Production

### Development Mode
- JWT cookies use `SameSite=Lax` for easier testing
- Secure flag disabled (allows HTTP)
- Default secrets provided automatically
- CORS allows localhost origins

### Production Mode
- JWT cookies use `SameSite=Strict`
- Secure flag enabled (HTTPS only)
- All secrets must be provided via environment
- CORS requires explicit whitelist

## Example Usage

### Browser/SPA Client

```javascript
// Login
const response = await fetch('/api/v1/login', {
  method: 'POST',
  headers: {'Content-Type': 'application/json'},
  credentials: 'include',  // Important!
  body: JSON.stringify({
    email: 'user@example.com',
    password: 'password123'
  })
});

// Make authenticated request
const domains = await fetch('/api/v1/domains', {
  credentials: 'include'  // Cookie automatically included
});

// Send email
const result = await fetch('/api/v1/send', {
  method: 'POST',
  headers: {'Content-Type': 'application/json'},
  credentials: 'include',
  body: JSON.stringify({
    from: 'user@example.com',
    to: ['recipient@example.com'],
    subject: 'Test',
    text: 'Hello world'
  })
});
```

### API Client (Python)

```python
import requests

# Login and get token
resp = requests.post('https://api.example.com/api/v1/login', 
  json={'email': 'user@example.com', 'password': 'password123'})
token = resp.cookies.get('jwt_token')

# Use token in header
headers = {'Authorization': f'Bearer {token}'}
domains = requests.get('https://api.example.com/api/v1/domains', 
  headers=headers)
```

## Error Responses

All errors follow consistent format:

```json
{
  "error": "Error message here"
}
```

Common HTTP status codes:
- `200 OK` - Success
- `400 Bad Request` - Invalid input
- `401 Unauthorized` - Authentication required
- `403 Forbidden` - Insufficient permissions
- `404 Not Found` - Resource not found
- `429 Too Many Requests` - Rate limited
- `500 Internal Server Error` - Server error