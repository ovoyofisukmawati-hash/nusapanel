# Authentication, MFA, and tenant authorization status

This milestone adds optional TOTP MFA and session rotation to the existing single-user-role scaffold. It does **not** implement multi-tenant RBAC and is not production-ready.

## MFA configuration and use

Set `NUSAPANEL_MFA_ENCRYPTION_KEY` to a secret 32-byte key encoded as 64 hex characters. Generate one with `openssl rand -hex 32`; store it in a secrets manager and keep a protected backup. Loss of the key makes enrolled TOTP secrets unusable. Never commit it.

A logged-in user can call:

1. `POST /api/auth/mfa/setup` (CSRF required) to create a pending TOTP secret. The raw secret/otpauth URL is returned once; add it to an authenticator app.
2. `POST /api/auth/mfa/enable` with `{"code":"123456"}` (CSRF required) to confirm enrollment.
3. Login with `{"email":"...","password":"...","mfaCode":"123456"}` thereafter.
4. `POST /api/auth/mfa/disable` with a current code to disable and revoke that user's sessions.

TOTP uses 30-second SHA-1 codes and accepts a one-step clock window. Secrets are AES-GCM encrypted in PostgreSQL. There are no recovery codes, email reset, MFA admin recovery, or device-management flow; losing the authenticator may lock out the account. Enabling MFA is optional in this scaffold.

## Session rotation

`POST /api/auth/session/rotate` requires an authenticated cookie session and CSRF header. It atomically deletes the current session and creates a new random session/CSRF token with a fresh eight-hour expiry. The old session is invalid after commit. API-key sessions cannot use this endpoint.

## Not implemented / security boundary

Tenant membership, tenant-scoped resource ownership, per-tenant roles, invites/user administration, recovery codes, password reset, and independent testing are not implemented. Existing files/databases remain global. Do not use this as a multi-tenant hosting system or claim production readiness. See `docs/SECURITY_ROADMAP.md` and `docs/OPERATIONS_READINESS.md`.
