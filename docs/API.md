# API Documentation

Base URL: `http://localhost:8080/api/v1`

## Authentication

All API endpoints except `/login` require authentication via JWT token in httpOnly cookie.

### Login
```http
POST /api/v1/login
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "password123"
}
```

Response:
```json
{
  "token": "jwt-token",
  "expires_in": 86400,
  "user": {
    "id": 1,
    "email": "user@example.com",
    "quota_bytes": 10737418240,
    "is_active": true
  }
}
```

### Logout
```http
POST /api/v1/logout
```

### Refresh Token
```http
POST /api/v1/refresh
```

## Mail Operations

### Send Mail
```http
POST /api/v1/mail/send
Content-Type: application/json

{
  "to": ["recipient@example.com"],
  "cc": [],
  "bcc": [],
  "subject": "Test Email",
  "body": "Email content",
  "html": "<p>HTML content</p>",
  "attachments": []
}
```

Response:
```json
{
  "message_id": "<unique-message-id@example.com>",
  "status": "sent",
  "timestamp": "2024-01-01T12:00:00Z"
}
```

### Search Mail
```http
GET /api/v1/mail/search?q=keyword&folder=INBOX&limit=50
```

Response:
```json
{
  "messages": [
    {
      "uid": 123,
      "message_id": "<id@example.com>",
      "from": "sender@example.com",
      "subject": "Email Subject",
      "date": "2024-01-01T12:00:00Z",
      "size": 1024,
      "flags": ["\\Seen"]
    }
  ],
  "total": 100,
  "folder": "INBOX"
}
```

### Get Message
```http
GET /api/v1/mail/{uid}
```

Response:
```json
{
  "uid": 123,
  "message_id": "<id@example.com>",
  "from": "sender@example.com",
  "to": ["recipient@example.com"],
  "subject": "Email Subject",
  "date": "2024-01-01T12:00:00Z",
  "body": "Plain text content",
  "html": "<p>HTML content</p>",
  "attachments": [],
  "headers": {}
}
```

### Mark as Read
```http
PUT /api/v1/mail/{uid}/read
```

### Mark as Unread
```http
PUT /api/v1/mail/{uid}/unread
```

### Delete Message
```http
DELETE /api/v1/mail/{uid}
```

### Move Message
```http
PUT /api/v1/mail/{uid}/move
Content-Type: application/json

{
  "folder": "Trash"
}
```

## Folder Operations

### List Folders
```http
GET /api/v1/folders
```

Response:
```json
{
  "folders": [
    {
      "name": "INBOX",
      "message_count": 42,
      "unread_count": 5
    },
    {
      "name": "Sent",
      "message_count": 100,
      "unread_count": 0
    }
  ]
}
```

### Create Folder
```http
POST /api/v1/folders
Content-Type: application/json

{
  "name": "New Folder"
}
```

### Delete Folder
```http
DELETE /api/v1/folders/{name}
```

## Admin Operations (API Key Required)

All admin endpoints require `X-API-Key` header.

### Domain Management

#### List Domains
```http
GET /api/v1/admin/domains?limit=10&offset=0
X-API-Key: your-api-key
```

#### Create Domain
```http
POST /api/v1/admin/domains
Content-Type: application/json
X-API-Key: your-api-key

{
  "name": "example.com"
}
```

#### Update Domain
```http
PUT /api/v1/admin/domains/{id}
Content-Type: application/json
X-API-Key: your-api-key

{
  "status": "active"
}
```

#### Delete Domain
```http
DELETE /api/v1/admin/domains/{id}
X-API-Key: your-api-key
```

### User Management

#### List Users
```http
GET /api/v1/admin/users?domain_id=1&limit=10&offset=0
X-API-Key: your-api-key
```

#### Create User
```http
POST /api/v1/admin/users
Content-Type: application/json
X-API-Key: your-api-key

{
  "domain": "example.com",
  "username": "newuser",
  "password": "secure-password",
  "quota_bytes": 10737418240
}
```

#### Update User
```http
PUT /api/v1/admin/users/{id}
Content-Type: application/json
X-API-Key: your-api-key

{
  "password": "new-password",
  "quota_bytes": 21474836480,
  "is_active": true
}
```

#### Delete User
```http
DELETE /api/v1/admin/users/{id}
X-API-Key: your-api-key
```

### Alias Management

#### List Aliases
```http
GET /api/v1/admin/aliases?domain_id=1&limit=10&offset=0
X-API-Key: your-api-key
```

#### Create Alias
```http
POST /api/v1/admin/aliases
Content-Type: application/json
X-API-Key: your-api-key

{
  "domain": "example.com",
  "source": "alias",
  "destination": "user@example.com"
}
```

#### Update Alias
```http
PUT /api/v1/admin/aliases/{id}
Content-Type: application/json
X-API-Key: your-api-key

{
  "destination": "newuser@example.com",
  "is_active": true
}
```

#### Delete Alias
```http
DELETE /api/v1/admin/aliases/{id}
X-API-Key: your-api-key
```

## Webhook Management

### Register Webhook
```http
POST /api/v1/webhooks
Content-Type: application/json

{
  "url": "https://example.com/webhook",
  "events": ["delivery.success", "delivery.failure"],
  "secret": "webhook-secret"
}
```

### List Webhooks
```http
GET /api/v1/webhooks
```

### Delete Webhook
```http
DELETE /api/v1/webhooks/{id}
```

## Server-Sent Events

### Subscribe to Events
```http
GET /api/v1/events
Accept: text/event-stream
```

Events:
- `new-mail` - New message received
- `delivery-status` - Delivery status update
- `quota-warning` - Quota threshold reached

## Health and Monitoring

### Liveness Check
```http
GET /health/live
```

Response:
```json
{
  "status": "ok",
  "timestamp": "2024-01-01T12:00:00Z"
}
```

### Readiness Check
```http
GET /health/ready
```

Response:
```json
{
  "status": "ok",
  "checks": {
    "database": "ok",
    "dovecot": "ok"
  }
}
```

### Metrics
```http
GET /metrics
```

Returns Prometheus-formatted metrics.

## Error Responses

All errors follow this format:
```json
{
  "error": "Error message",
  "code": "ERROR_CODE",
  "details": {}
}
```

Common HTTP status codes:
- `200` - Success
- `201` - Created
- `400` - Bad Request
- `401` - Unauthorized
- `403` - Forbidden
- `404` - Not Found
- `429` - Too Many Requests
- `500` - Internal Server Error

## Rate Limiting

Default limits:
- Authentication endpoints: 5 requests per minute
- Mail operations: 30 requests per minute
- Admin operations: 100 requests per minute

Rate limit headers:
- `X-RateLimit-Limit` - Request limit
- `X-RateLimit-Remaining` - Remaining requests
- `X-RateLimit-Reset` - Reset timestamp