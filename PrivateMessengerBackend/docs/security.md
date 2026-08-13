# Security

> **Status:** Updated incrementally. Full review in Phase 8.

## Authentication Model

```
Login → verify credentials → verify device
     → short-lived access token (JWT)
     → long-lived rotating refresh token (cryptographically random, stored hashed)
```

### Access tokens
- Short TTL (default 15 minutes)
- Minimum claims: `user_id`, `device_id`, `session_id`
- Validated on every protected request
- Never contain private data

### Refresh tokens
- Cryptographically random
- Stored as Argon2id hash; raw value never persisted
- Rotate on every use
- Reuse detection: if a consumed token is replayed, the entire session family
  is revoked

### Passwords
- Argon2id with unique salts
- Never logged, never stored plaintext
- Login attempts rate-limited

---

## Authorization Principles

- Identity is always derived from the verified access token, never from request body.
- Every protected resource verifies conversation membership / device ownership / etc.
- Fail closed: if authorization cannot be completed, access is denied.

---

## Threat Model

| Threat | Mitigation |
|---|---|
| Network observer | TLS (HTTPS/WSS) mandatory in production |
| Database leak | Hashed passwords, hashed refresh tokens, E2EE ciphertext |
| Server operator reads messages | E2EE — private keys remain on device |
| Stolen access token | Short TTL; revoke session to invalidate |
| Stolen refresh token | Rotation + reuse detection; revoke session family |
| Compromised/revoked device | Device revocation disconnects WS, invalidates sessions |
| Brute-force login | Rate limiting per account + coarse IP |
| Replay attacks | Idempotency keys, token rotation |
| SQL injection | Parameterised queries only; no string concatenation |

---

## Audit Events

Security-sensitive events are written to `audit_events`. See `internal/audit`.

Examples: `auth.login_success`, `auth.refresh_reuse_detected`, `device.revoked`,
`password.changed`, `account.deleted`.

Audit metadata never contains plaintext messages, passwords, tokens, or private keys.

---

## Logging Safety

Structured logs must never include:
- Plaintext message content
- Passwords or password hashes
- Access or refresh tokens
- Private encryption keys
- Full Authorization headers
- Database credentials

---

## Production Checklist (§99)

See [PROGRESS.md](../PROGRESS.md) — Production Readiness Gate section.
