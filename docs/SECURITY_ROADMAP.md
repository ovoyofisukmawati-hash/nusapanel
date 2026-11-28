# Auth, quotas, observability, and host-agent implementation plan

This plan is intentionally explicit about deferred work. It does not expose host commands or claim production readiness.

## Ordered milestones

1. **Authentication hardening**: distributed login throttling, MFA with protected secret storage and recovery codes, password reset through verified one-time tokens, session rotation/revocation, and tests for CSRF/session fixation.
2. **Tenant security**: tenant/member tables, invitations, explicit permission matrix, resource ownership checks in each query and object-storage path, migration tests proving cross-tenant access is denied.
3. **Audit/observability**: append-only audit records with actor/tenant/request IDs and tamper-evident export, redaction tests, health/readiness endpoints, metrics with access controls and alert runbooks.
4. **Storage**: per-tenant byte/file quotas with concurrency-safe reservation, cleanup and consistency repair, malware/content policy and exhaustion tests.
5. **Operations**: encrypted off-host backups, retention, automated integrity verification and isolated restore drills.
6. **Host agent**: separate design and threat-model review first. Agent receives only typed, versioned operations; no shell strings, arbitrary executable, user-controlled paths, or generic sudo. Signed/expiring jobs, replay protection, mutual TLS, node revocation, strict least privilege and rollback tests are required.
7. **Hosting adapters**: only after agent review, provision Nginx virtual hosts from validated templates, ACME through a reviewed library/provider integration, and per-site PHP-FPM accounts. Test config in staging and rollback on failure. MariaDB/PostgreSQL customer adapters need separate credentials and ownership boundaries.
8. **Release assurance**: OS matrix, dependency/SBOM policy, independent security review, penetration tests by authorized reviewers, patch policy, incident response, and published support lifecycle.

## Acceptance criteria

Each milestone needs code review, automated tests, failure-injection tests and documented rollback. Tenant tests must show one tenant cannot list, download, modify, or infer another tenant's resources. Agent tests must prove unsupported operations are rejected and no arbitrary process execution path exists. Backup tests must restore into isolated staging and compare known checksums. External review findings must be resolved or explicitly accepted by the project security owner.
