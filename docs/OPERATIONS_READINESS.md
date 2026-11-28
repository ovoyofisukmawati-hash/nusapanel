# Operations readiness checklist (not a production certification)

This checklist records work that remains. A checked-in script or design document is not evidence that a control has passed an independent security review.

## Implemented in this milestone

- Login attempts are limited to 10 requests per remote address in a 15-minute fixed window, in one API process.
- Limiter state is in-memory and resets on process restart. Behind a reverse proxy, `RemoteAddr` is the proxy address; configure rate limiting at the trusted edge too. Do not trust arbitrary `X-Forwarded-For` values.
- Unit tests cover the limiter window, capacity, and address parsing.

## Still not implemented

- MFA/TOTP or recovery codes.
- Password reset / email delivery, session rotation endpoint, and session management UI.
- Multi-tenant membership and resource-scoped RBAC.
- Append-only, tamper-evident audit logging.
- Per-user/tenant upload quotas; current 25 MiB limit is per upload only.
- Prometheus metrics, tracing, alerting, or production observability.
- Host provisioning agent. No shell, sudo, arbitrary command execution, Nginx/PHP/TLS provisioning API is provided.
- MariaDB support, backup automation, verified restores, or independent penetration/security review.

## Backup and restore drill (operator-owned staging)

The Compose PostgreSQL volume and upload volume need coordinated, encrypted off-host backups. Before any backup schedule is considered valid, operators must implement retention, key management, monitoring, and restore testing. Restore only into an isolated staging environment; never point the drill at production.

Suggested manual checks: (1) create a staging backup of PostgreSQL and uploads; (2) verify artifact checksums and access controls; (3) restore into isolated staging with outbound access disabled; (4) verify login, metadata, file checksums and database connectivity; (5) record duration and failures; (6) securely remove staging data. No automated backup/restore is shipped yet.

## Release gate

Do not label NusaPanel production-ready until every required feature has implementation, automated tests, OS/version matrix coverage, restore drills, threat-model review, external security review, and documented incident response. Host operations must use typed allowlisted APIs and least privilege; a browser-accessible shell is prohibited.
