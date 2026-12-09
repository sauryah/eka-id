# EKA ID — REST API Reference

Base URL: `http://localhost:8080/api/v1`

All responses use standard JSON wrapping. Privileged endpoints require HTTP Bearer authentication:
```http
Authorization: Bearer <JWT_TOKEN>
```

### Rate Limiting Headers
All API responses include standard sliding-window rate limit headers:
- `X-RateLimit-Limit`: Maximum allowed requests within window (e.g. 100).
- `X-RateLimit-Remaining`: Number of remaining requests available.
- `X-RateLimit-Reset`: Duration in seconds until window resets.
- `Retry-After`: Returned on `HTTP 429 Too Many Requests` indicating wait seconds.

---

## Endpoints

### 1. Health & Observability
- `GET /health` — Service liveness check (returns W3C compliance status).
- `GET /ready` — Service readiness probe (probes PostgreSQL and Redis connectivity).
- `GET /api/v1/docs` — Interactive OpenAPI 3.0 documentation.
- `GET /api/v1/openapi.yaml` — Raw OpenAPI 3.0 YAML specification.

### 2. Authentication
- `POST /api/v1/auth/request-otp` [Rate Limited: 15 req/min]
  - Body: `{ "target": "user@example.com" }`
  - Returns: `{ "message": "Verification code dispatched", "target": "..." }` (plus `dev_otp` when running in non-production mock OTP mode).
- `POST /api/v1/auth/register` [Rate Limited: 15 req/min]
  - Body: `{ "email": "...", "phone": "...", "password": "... (min 8 chars)", "legal_name": "...", "date_of_birth": "YYYY-MM-DD", "otp_code": "123456" }`
  - Returns: `{ "token": "...", "user": { ... }, "identity": { "eka_id": "EKA-..." }, "profile": { ... } }`
- `POST /api/v1/auth/login` [Rate Limited: 15 req/min]
  - Body: `{ "email": "...", "password": "..." }`
  - Returns: JWT session token, user, identity, and profile details.

### 3. Identities & Decentralized Identifiers (DID)
- `GET /api/v1/identities/me` [Authorized]
  - Retrieves authenticated identity, subject DID (`did:eka:<eka_id>`), profile, and credentials.
- `GET /api/v1/identities/{ekaId}` [Public, 60 req/min]
  - Public lookup returning validity status, subject DID, and verification tier. Zero PII exposed.
- `GET /api/v1/did/{did}` [Public]
  - Resolves `did:eka:<eka_id>`, `did:eka:org:<slug>`, or `did:eka:issuer:platform` to an official W3C DID Core 1.0 Document (`application/did+ld+json`).

### 4. W3C Verifiable Credentials & Ephemeral QR Verification
- `GET /api/v1/credentials/{id}/w3c` [Public]
  - Exports an individual credential as a signed W3C Verifiable Credential (`application/credential+ld+json`).
- `POST /api/v1/credentials/verify-w3c` [Public]
  - Cryptographically verifies a W3C Verifiable Credential payload, checking Ed25519 signatures, issuer DID, and expiration date.
- `POST /api/v1/qr/generate` [Authorized]
  - Body: `{ "scopes": ["identity_valid", "legal_name"], "duration_minutes": 15 }` (1–60 minutes; allowed scopes: `identity_valid`, `legal_name`, `dob`, `age`, `photo`, `city_state`)
  - Returns: `{ "token": "...", "verify_url": "...", "expires_at": "...", "allowed_scopes": [...] }`
- `POST /api/v1/qr/verify` [Public, 60 req/min]
  - Body: `{ "token": "..." }`
  - Returns: `{ "status": "VERIFIED", "did": "did:eka:...", "disclosed_claims": { ... }, "verifiable_presentation": { ... } }`

### 5. Verification Requests (Consent Flow) & Real-Time Events
- `POST /api/v1/verification-requests` [Authorized: `ORG_ADMIN`, `ORG_MEMBER`, or `SYSTEM_ADMIN`]
  - Body: `{ "eka_id": "...", "purpose": "...", "requested_scopes": [...], "duration_days": 7 }`
- `GET /api/v1/verification-requests/pending` [Authorized User]
  - Lists active pending requests awaiting user consent.
- `POST /api/v1/verification-requests/{id}/respond` [Authorized User]
  - Body: `{ "approved": true }`
- `GET /api/v1/events/stream` [Authorized, SSE]
  - Real-time Server-Sent Events stream (`CONSENT_REQUEST_CREATED`, `CONSENT_REQUEST_RESPONDED`, `AMENDMENT_STATUS_CHANGED`). Supports `?token=<JWT>` for browser `EventSource` and optional `?topic=<id>`.

### 6. Supporting Documents & Identity Amendments
- `POST /api/v1/identities/me/documents` [Authorized User]
  - Accepts `multipart/form-data` (`file`, `document_type`) or JSON (`document_type`, `document_name`, `mime_type`, base64 `file_content`). Max 10 MB; allowed MIME types: `application/pdf`, `image/png`, `image/jpeg`, `image/webp`. Computes SHA-256 checksum.
- `GET /api/v1/identities/me/documents` [Authorized User]
  - Lists uploaded KYC documents metadata (checksums, sizes, statuses) for the authenticated identity.
- `POST /api/v1/identities/me/amendments` [Authorized User]
  - Body: `{ "requested_changes": { "legal_name": "...", "city": "..." }, "justification": "...", "document_ids": ["..."] }`
  - Creates a `PENDING_REVIEW` amendment request with before-value snapshot and verified ownership check on attached `document_ids`.
- `GET /api/v1/identities/me/amendments` [Authorized User]
  - Lists amendment requests and attached document metadata for the authenticated identity.

### 7. Administration (`SYSTEM_ADMIN` Required)
- `GET /api/v1/admin/identities` — Paginated identity list (`limit`, `offset`).
- `POST /api/v1/admin/identities/{id}/status` — Update identity status (`ACTIVE`, `SUSPENDED`, `REVOKED`, `DECEASED`).
- `GET /api/v1/admin/duplicates` — List pending flagged suspicious duplicate records (demographic + biometric facial matches).
- `POST /api/v1/admin/duplicates/{id}/resolve` — Body: `{ "status": "RESOLVED_FALSE_POSITIVE" | "RESOLVED_DUPLICATE" }`.
- `GET /api/v1/admin/audit` — Paginated immutable audit event log (`limit`, `offset`, optional `actor_id`, `resource_id`).
- `GET /api/v1/admin/amendments` — Paginated identity amendment review queue (`limit`, `offset`).
- `POST /api/v1/admin/amendments/{id}/review` — Body: `{ "approved": true | false, "rejection_reason": "..." }`.
