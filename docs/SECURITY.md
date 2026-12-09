# EKA ID — Security & Cryptographic Rationale

## Threat Model & Security Controls

### 1. Public Identifier Enumeration Attacks
- **Mitigation**: EKA IDs are 8-character Crockford Base32 strings sourced from `crypto/rand`.
- Permutation space exceeds 1.09 trillion combinations.
- Rate limiting on `/api/v1/identities/{ekaId}` and `/api/v1/qr/verify` (60 requests per minute per IP) prevents dictionary sweeps.

### 2. Physical & Optical QR Harvesting
- **Mitigation**: Static QR codes that print personal data directly are strictly banned.
- All QR codes encode ephemeral HTTPS URLs with cryptographically random 256-bit tokens.
- Tokens expire within 1 to 60 minutes, enforce selective disclosure scopes, and are invalidated upon first scan (single-use replay protection).

### 3. Password, JWT & Credential Security
- Passwords are hashed using **bcrypt** (`bcrypt.DefaultCost`) with server-side length validation (8–128 characters).
- W3C Verifiable Credentials and Presentations are signed using asymmetric **Ed25519** (`Ed25519Signature2020`).
- Production mode (`ENVIRONMENT=production`) rejects default development `JWT_SECRET` values and wildcard CORS (`*`).
- Secrets, passwords, OTPs, API keys, authorization headers, and tokens are recursively stripped and redacted (`[REDACTED]`) before audit persistence.

### 4. Role-Based Access Control (RBAC) & IDOR Protection
- Strict boundary between `USER`, `ORG_MEMBER`, `ORG_ADMIN`, and `SYSTEM_ADMIN`.
- Creating verification requests (`POST /api/v1/verification-requests`) requires `ORG_ADMIN`, `ORG_MEMBER`, or `SYSTEM_ADMIN`.
- System admin routes enforce `RequireRole(domain.RoleSystemAdmin)`.
- Users can only respond to consent requests belonging to their own `IdentityID`, and amendment requests verify ownership of every attached `document_id`.
- Supporting document uploads enforce a 10 MB size cap, filename sanitization, and a strict MIME allowlist (`application/pdf`, `image/png`, `image/jpeg`, `image/webp`).

### 5. HTTP Security Controls
- API responses include `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy`, and `Permissions-Policy`.
- Next.js responses include `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy`, and disabled `X-Powered-By`.

### 6. Vulnerability Reporting
Please report any potential vulnerabilities to security@eka.dev.
