# Developer Handover Document — Go Mail Platform (Dovecot-Centric)
*Last updated:* 2025-08-17

---

## 1. Project Goals

- Build a complete **mail platform** while writing the least possible custom code.
- Leverage **Dovecot** for mailbox storage, IMAP/POP access, LMTP delivery, submission (SMTP AUTH), quotas, Sieve, and admin via **doveadm HTTP**.
- Centralize **user auth** in Dovecot against **Postgres** (passdb/userdb). MTA layer knows only about **domains**.
- Provide a **Go application** that:
  - Installs/provisions Dovecot + Postgres (SQLite for local development).
  - Exposes a **Backend-For-Frontend (BFF)** with REST APIs for the SPA webmail client and external integrators.
  - Accepts **JSON-style submissions** (API), converts to RFC 5322 messages, ensures **Sent** copy is saved, and submits via SMTP to Dovecot **Submission**.
  - Serves static assets for a **JamStack SPA** webmail UI, no # routing, HTML, CSS (tailwind) and Vanilla JS.
- Make maximal use of Dovecot’s functionality (doveadm, LMTP, Submission, Sieve, FTS) and only write glue/orchestration code.

---

## 2. Components and Responsibilities

### 2.1 Dovecot
- **Protocols:** `imap lmtp submission` (+ `pop3` optional).
- **Auth:** `passdb sql` / `userdb sql` → Postgres.
- **Storage:** `mdbox` under `/var/vmail/%d/%n`.
- **Delivery:** **LMTP** for local mail (runs Sieve, quota checks, indexes, flags).
- **Submission:** Listeners on 587 (STARTTLS) and optionally 465 (implicit TLS). Terminates SMTP AUTH, proxies to MTA.
- **Admin:** **doveadm HTTP API** for mailbox/user ops; used by Go app.

### 2.2 Postgres
- Stores **domains, users, aliases, quotas**; Dovecot reads (and optionally writes) via SQL.
- Go app uses same DB for admin UX/reporting.

### 2.3 MTA (GoMail or minimal Postfix)
- Knows **domains only** (no users). Trusted by Dovecot Submission.
- Local recipients → LMTP to Dovecot; external recipients → normal SMTP relay.
- Handles queueing, retries, and outbound hygiene (SPF/DKIM/DMARC).

### 2.4 Go Application
- **Provisioner:** install packages, create `vmail` user, write Dovecot config, initialize Postgres schema.
- **BFF API:** REST endpoints for users/domains/mailboxes, search, send, doveadm-wrapped ops.
- **JSON submission handler:** JSON → RFC 5322 → `doveadm save` to \Sent → SMTP submit to Dovecot Submission.
- **Static server:** serves SPA assets (e.g., `/webmail/*`) and API under `/api/*`.
- **Security:** secures doveadm HTTP (bind, firewall, API key), TLS for public endpoints.

---

## 3. Message Flows

### 3.1 Incoming (Internet → local user)
1. MTA receives on port 25.
2. Local recipient → **LMTP → Dovecot** → stored in `mdbox`.
3. Client reads via IMAP.

### 3.2 Outgoing (MUA → Internet)
1. Client connects to **Dovecot Submission** (587/465), authenticates as user.
2. Dovecot proxies to MTA → outbound delivery.
3. Sent copy handled by the MUA (APPEND) or BURL; server supports both.

### 3.3 Outgoing (API JSON → Internet) — *Server-side Sent copy*
1. API receives JSON payload.
2. Build RFC 5322 message (From/To/Date/Message-ID/MIME parts).
3. **doveadm save** the raw message into user’s `Sent`.
4. Submit the same message via SMTP to **Dovecot Submission**; MTA relays.

---

## 4. Database Schema (minimum viable)

```sql
-- Domains
create table domains (
  id serial primary key,
  name citext unique not null,
  status text default 'active' check (status in ('active','suspended'))
);

-- Users
create table users (
  id serial primary key,
  domain_id int not null references domains(id) on delete cascade,
  username citext not null,        -- localpart (without domain) or full address; pick one and be consistent
  email citext generated always as (username || '@' || (select name from domains d where d.id = domain_id)) stored,
  password_hash text not null,     -- e.g., Dovecot-compatible scheme (ARGON2ID, SHA512-CRYPT, etc.)
  quota_bytes bigint default 0,    -- 0 = unlimited
  is_active boolean default true,
  unique(domain_id, username)
);

-- Aliases
create table aliases (
  id serial primary key,
  domain_id int not null references domains(id) on delete cascade,
  src citext not null,             -- localpart or full address
  dst citext not null,             -- full address (can be multiple comma-separated)
  is_active boolean default true,
  unique(domain_id, src)
);
```

> **Note:** Use distinct DB roles: `dovecot_reader` (read-only) and `app_writer` (rw).

### 4.1 Alias Resolution Flow

Aliases are resolved at the **MTA level** before LMTP delivery to Dovecot:

1. **MTA receives mail** for `alias@example.com`
2. **MTA queries Postgres** for alias mapping:
   ```sql
   SELECT dst FROM aliases 
   JOIN domains ON domains.id = aliases.domain_id
   WHERE src = 'alias' AND domains.name = 'example.com' AND is_active = true;
   ```
3. **MTA expands** the alias to destination(s)
4. **For local destinations:** deliver via LMTP to Dovecot
5. **For external destinations:** queue for outbound delivery

**Implementation Options:**

**Option A: Postfix** (if using Postfix as MTA)
```
# main.cf
virtual_alias_maps = pgsql:/etc/postfix/pgsql-virtual-alias.cf

# /etc/postfix/pgsql-virtual-alias.cf
hosts = 127.0.0.1
dbname = mail
user = postfix_reader
password = ***
query = SELECT dst FROM aliases JOIN domains ON domains.id = aliases.domain_id 
        WHERE src = '%u' AND domains.name = '%d' AND is_active = true
```

**Option B: Go MTA** (if building custom)
- Query aliases table during RCPT TO phase
- Expand aliases recursively (with loop detection)
- Forward to final destinations

**API Endpoints for Alias Management:**
```
POST /api/aliases
{ "domain": "example.com", "src": "support", "dst": "fred@example.com,jane@example.com" }

GET /api/aliases?domain=example.com

DELETE /api/aliases/{id}
```

---

## 5. Dovecot Configuration Sketch

> Paths and packaging differ by distro. The following snippets are indicative.

**/etc/dovecot/dovecot.conf**
```conf
protocols = imap lmtp submission
listen = *

mail_location = mdbox:/var/vmail/%d/%n

!include conf.d/*.conf
```

**/etc/dovecot/conf.d/10-auth.conf**
```conf
disable_plaintext_auth = yes
auth_mechanisms = plain login
!include auth-sql.conf.ext
```

**/etc/dovecot/conf.d/auth-sql.conf.ext**
```conf
passdb {
  driver = sql
  args = /etc/dovecot/dovecot-sql.conf.ext
}
userdb {
  driver = sql
  args = /etc/dovecot/dovecot-sql.conf.ext
}
```

**/etc/dovecot/dovecot-sql.conf.ext**
```conf
driver = pgsql
connect = host=127.0.0.1 dbname=mail user=dovecot_reader password=***
default_pass_scheme = ARGON2ID

password_query = SELECT username AS user, password_hash AS password FROM users
  JOIN domains ON domains.id = users.domain_id
  WHERE (username = split_part('%u','@',1) OR email = '%u') AND is_active = true AND domains.status = 'active';

user_query = SELECT
  '/var/vmail/' || domains.name || '/' || users.username AS home,
  'vmail' AS uid,
  'vmail' AS gid,
  '*:bytes=' || quota_bytes AS quota_rule
FROM users
JOIN domains ON domains.id = users.domain_id
WHERE (username = split_part('%u','@',1) OR email = '%u');
```

**Submission (port 587)**
```conf
service submission-login {
  inet_listener submission {
    port = 587
  }
}
protocol submission {
  # TLS settings; reuse imap tls where appropriate
  submission_max_mail_size = 50M
  # Proxy target (MTA that knows only domains)
  smtp_backend_address = 127.0.0.1
  smtp_backend_port = 2525
  # Optional: enable BURL/URLAUTH for MUAs
  submission_backend_capabilities = burl
}
```

**LMTP**
```conf
protocol lmtp {
  mail_plugins = $mail_plugins sieve
}
service lmtp {
  inet_listener lmtp {
    address = 127.0.0.1
    port = 24
  }
}
```

**Special-Use (Sent/Drafts/Trash)**
```conf
namespace inbox {
  inbox = yes
  mailbox Sent {
    special_use = \Sent
    auto = subscribe
  }
  mailbox Drafts {
    special_use = \Drafts
    auto = subscribe
  }
  mailbox Trash {
    special_use = \Trash
    auto = subscribe
  }
}
```

**Doveadm HTTP**
```conf
service doveadm {
  inet_listener http {
    address = 127.0.0.1
    port = 9900
  }
}
doveadm_api_key = replace-with-long-random-string
```

---

## 6. Go BFF — API Design

### 6.1 Authentication
- **End-user auth** for webmail/API: authenticate against Dovecot (reuse the same Postgres credentials).
  - Login endpoint verifies credentials against database (Argon2id hashes)
  - JWT tokens stored in httpOnly, SameSite cookies (secure in production)
  - No CSRF tokens needed due to SameSite cookie protection
  - API clients can still use Bearer tokens in Authorization header
- **Service-to-Dovecot**:
  - Calls to **doveadm HTTP** use the `doveadm_api_key`.
  - SMTP submission uses the end-user's credentials (or a service principal "send-as" token).

### 6.2 Endpoints (examples)

#### Create Domain
```
POST /api/domains
Content-Type: application/json

{ "name": "example.com", "status": "active" }

200 OK
{ "id": 1, "name": "example.com", "status": "active" }
```

#### Create User
```
POST /api/users
Content-Type: application/json

{
  "domain": "example.com",
  "username": "fred",
  "password": "plaintext-or-prehashed",
  "quota_bytes": 10737418240
}

201 Created
{
  "id": 42,
  "email": "fred@example.com",
  "quota_bytes": 10737418240
}
```

- Implementation notes:
  - Hash passwords to a **Dovecot-compatible** scheme (e.g., ARGON2ID) before storing.
  - After creating user, ensure special-use mailboxes exist (see **mailbox create** below).

#### Create Mailbox (wraps doveadm)
```
POST /api/mailboxes
Content-Type: application/json

{ "user": "fred@example.com", "name": "Archive/2025", "special_use": null }

200 OK
{ "ok": true }
```

Server action:
- `POST http://127.0.0.1:9900/doveadm/v1` with body akin to:
```json
{ "commands": [ { "cmd": "mailbox create", "user": "fred@example.com", "mailbox": "Archive/2025" } ] }
```

#### Save to Sent (explicit API)
```
POST /api/messages/sent
Content-Type: application/json

{
  "user": "fred@example.com",
  "raw": "BASE64_OF_RFC5322_MESSAGE"
}
```
Server:
- Decode, call **doveadm save** into `Sent`.

Doveadm HTTP body:
```json
{
  "commands": [
    {
      "cmd": "save",
      "user": "fred@example.com",
      "mailbox": "Sent",
      "flags": ["\Seen"],
      "message": "raw RFC5322 message here"
    }
  ]
}
```

#### JSON Submission (Send Mail + ensure Sent)
```
POST /api/send
Content-Type: application/json

{
  "from": "fred@example.com",
  "to": ["jane@remote.tld"],
  "cc": [],
  "bcc": [],
  "subject": "Hello",
  "text": "Hi Jane, ...",
  "html": "<p>Hi Jane, ...</p>",
  "attachments": [
    { "filename": "note.txt", "content_base64": "..." }
  ],
  "headers": { "X-Custom": "value" }
}
```

**Server flow:**
1. Build RFC 5322 (ensure `Message-ID` + `Date`).
2. `doveadm save` → `user=fred@example.com`, `mailbox=Sent`, `flags=["\Seen"]`.
3. SMTP submit to Dovecot Submission (`localhost:587`) using `fred@example.com` credentials (or service principal with `Sender:`/`X-Original-From:`).

**Response**
```
202 Accepted
{ "queue_id": "abc123", "status": "queued", "message_id": "<generated-id@example.com>" }
```

**Error Handling & Delivery Status**

The Go app should maintain a delivery status table:
```sql
create table delivery_status (
  id serial primary key,
  queue_id text unique not null,
  message_id text not null,
  user_email citext not null,
  status text not null check (status in ('queued','sending','delivered','failed','bounced')),
  attempt_count int default 0,
  last_error text,
  created_at timestamptz default now(),
  updated_at timestamptz default now()
);
```

**Status Polling Endpoint**
```
GET /api/send/status/{queue_id}

200 OK
{
  "queue_id": "abc123",
  "status": "delivered",
  "message_id": "<generated-id@example.com>",
  "attempts": 1,
  "last_updated": "2025-08-17T10:05:00Z"
}
```

**Webhook for Delivery Events (optional)**
```
POST /api/webhooks/delivery
{
  "queue_id": "abc123",
  "status": "delivered",
  "timestamp": "2025-08-17T10:05:00Z",
  "details": { "remote_host": "mx.remote.tld", "response": "250 OK" }
}
```

Implementation notes:
- Parse MTA logs or use milter/policy service to capture delivery events
- Retry failed sends with exponential backoff (max 3 attempts)
- Clean up old status records after 30 days

#### Search (via doveadm HTTP)
```
GET /api/messages/search?user=fred@example.com&q=from:jane since:2025-08-01
```

**Implementation:** Use doveadm HTTP exclusively for consistency and to avoid managing IMAP connection pools.

Server workflow:
1. Parse query string into doveadm search syntax
2. Execute doveadm search to get UIDs:
```json
{
  "commands": [{
    "cmd": "search",
    "user": "fred@example.com",
    "query": ["HEADER", "From", "jane", "SINCE", "01-Aug-2025"]
  }]
}
```
3. Batch fetch message metadata using UIDs:
```json
{
  "commands": [{
    "cmd": "fetch",
    "user": "fred@example.com",
    "fields": ["uid", "flags", "hdr.from", "hdr.to", "hdr.subject", "date.received", "size.physical", "body.snippet"],
    "search": ["uid", "12345,12346,12347"]
  }]
}
```

Response format:
```json
{
  "messages": [
    {
      "uid": "12345",
      "mailbox": "INBOX",
      "from": "Jane <jane@remote.tld>",
      "subject": "Re: Hello",
      "date": "2025-08-15T09:30:00Z",
      "flags": ["\\Seen", "\\Answered"],
      "size": 2048,
      "snippet": "Hi Fred, thanks for..."
    }
  ],
  "total": 3
}
```

#### Maintenance
```
POST /api/reindex
{ "user": "fred@example.com", "mailbox": "INBOX" }

POST /api/quota/recalc
{ "user": "fred@example.com" }
```

---

## 7. JSON-to-RFC5322 Construction (Server-Side)

- Always set: `Message-ID`, `Date` (RFC 2822 format), `MIME-Version: 1.0`.
- Multipart rules:
  - If both `text` and `html`, use `multipart/alternative`.
  - If attachments present, top-level `multipart/mixed` with the alternative part as first child.
- Preserve input `headers`, but sanitize `From`, `To`, `Cc`, `Bcc` to canonical RFC addresses.
- Sign with DKIM at the **MTA** stage (not in app).

---

## 8. Webmail SPA + BFF

- SPA (React/Vue/Svelte) built and emitted to `./web/build`.
- Go app mounts static files at `/webmail/` and rewrites SPA routes to `index.html`.
- BFF endpoints under `/api/*` with cookie or bearer-session auth.
- For message listing/reading, use BFF methods that wrap doveadm/IMAP to avoid exposing IMAP directly to the browser.

---

## 9. Security

- **Transport:** TLS everywhere (IMAPS, Submission, BFF HTTPS).
- **Doveadm HTTP:** bind to localhost or private interface, firewall, API key header (e.g., `Authorization: Bearer <key>`), and consider mTLS internally.
- **Rate limits:** place user-level rate limits on submission and API `/send`.
- **Permissions:** app runs as unprivileged user; Dovecot processes use `vmail` uid/gid for storage paths.
- **Secrets:** store DSNs and keys via environment or secret manager; never in repo.

---

## 10. Observability

- **Structured logs** (JSON) from the Go app; include correlation IDs across `/send` → doveadm → SMTP.
- **Metrics:** Prometheus—submission count, LMTP deliveries, save-to-Sent latency, queue depth from MTA.
- **Tracing:** optional OpenTelemetry around `/send` workflow.

---

## 11. Performance Tuning

### 11.1 Dovecot Baseline Parameters

Add these to `/etc/dovecot/conf.d/10-master.conf`:
```conf
# Process limits for typical workload (adjust based on concurrent users)
default_process_limit = 256
default_client_limit = 1000

service imap-login {
  process_min_avail = 4
  service_count = 0  # unlimited
}

service imap {
  process_limit = 1024
  client_limit = 1  # one connection per process for better isolation
}

service lmtp {
  process_min_avail = 2
  process_limit = 100
}

service auth {
  client_limit = 2000  # should be higher than max connections
}
```

Memory and cache settings in `/etc/dovecot/conf.d/10-mail.conf`:
```conf
# Mailbox cache (per-user)
mail_cache_min_mail_count = 10
mailbox_list_index = yes

# mdbox specific optimizations
mdbox_rotate_size = 10M
mdbox_rotate_interval = 1d

# Full-text search (if using)
plugin {
  fts = lucene  # or solr, xapian
  fts_lucene = whitespace_chars=@.
}
```

Authentication cache in `/etc/dovecot/conf.d/10-auth.conf`:
```conf
auth_cache_size = 10M
auth_cache_ttl = 1 hour
auth_cache_negative_ttl = 1 hour
```

### 11.2 System Tuning

```bash
# /etc/sysctl.d/99-mail.conf
net.core.somaxconn = 1024
net.ipv4.tcp_fin_timeout = 20
net.ipv4.tcp_keepalive_time = 300
fs.file-max = 100000

# Apply with: sysctl -p /etc/sysctl.d/99-mail.conf
```

### 11.3 Monitoring Thresholds

- **IMAP connections:** Alert if > 80% of `default_client_limit`
- **Auth cache hit rate:** Should be > 90% for normal operation
- **mdbox rotation:** Monitor for files > 50MB (indicates rotation failure)
- **LMTP queue:** Alert if delivery latency > 5 seconds

## 12. Deployment Notes

- Single host MVP: SQLite is acceptable, but **Postgres is recommended** to avoid migration later.
- For scale/HA: put Postgres behind managed HA, front Dovecot with HAProxy/Keepalived, run MTA separately.
- Backups: snapshot `/var/vmail` + Postgres; verify restores with `dsync` and login tests.

---

## 13. Test Plan (happy path)

1. **Provision**
   - Run installer → Postgres schema, Dovecot config, doveadm HTTP key.
2. **Create domain/user**
   - `POST /api/domains`, `POST /api/users`.
3. **Ensure special-use mailboxes**
   - `POST /api/mailboxes` to create/subscribe `Sent`, `Drafts`, `Trash`.
4. **API send**
   - `POST /api/send` JSON → verify message delivered externally and appears in `Sent` with identical `Message-ID`.
5. **MUA send**
   - Configure a test client to use Submission on 587 → send; verify BURL (optional) and Sent copy.
6. **Search**
   - `GET /api/messages/search` → confirm results and flags.
7. **Quota**
   - Set tiny quota, send until exceeded → verify 552 on submission and correct quota reporting.

---

## 14. Reference Payloads (copy/paste)

### 14.1 Doveadm HTTP — mailbox create
```http
POST http://127.0.0.1:9900/doveadm/v1
Authorization: Bearer <DOVEADM_API_KEY>
Content-Type: application/json

{
  "commands": [
    { "cmd": "mailbox create", "user": "fred@example.com", "mailbox": "Sent" }
  ]
}
```

### 14.2 Doveadm HTTP — save to Sent
```http
POST http://127.0.0.1:9900/doveadm/v1
Authorization: Bearer <DOVEADM_API_KEY>
Content-Type: application/json

{
  "commands": [{
    "cmd": "save",
    "user": "fred@example.com",
    "mailbox": "Sent",
    "flags": ["\\Seen"],
    "message": "From: Fred <fred@example.com>\r\nTo: Jane <jane@remote.tld>\r\nSubject: Hello\r\nDate: Tue, 12 Aug 2025 10:00:00 +0000\r\nMessage-ID: <abc123@example.com>\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\n\r\nHi Jane..."
  }]
}
```

### 14.3 Go SMTP submit (pseudocode)
```go
// Dial Submission
c, _ := smtp.Dial("127.0.0.1:587")
defer c.Close()

// StartTLS if needed; then AUTH as fred@example.com
// Use c.Auth(sasl.Plain(...))

// MAIL FROM / RCPT TO / DATA with the *same* raw RFC 5322 used for doveadm save
```

---

## 15. FAQ

- **Why not store message bodies in Postgres?** Dovecot’s storage/indexing is optimized for filesystem/object backends; SQL blobs are not a supported mailbox backend.
- **Does `doveadm save` run Sieve?** No. That’s fine for Sent folder. Quota still applies.
- **Can MUAs avoid double-upload?** Yes—Dovecot Submission supports BURL/URLAUTH; clients may APPEND once and reference it during send.

---

## 16. Ownership

- **Mail protocols & storage:** Dovecot
- **Queues & outbound:** MTA
- **APIs, provisioning, UI backend, JSON submission:** Go app
- **Data:** Postgres

---

*End of handover document.*
