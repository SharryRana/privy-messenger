# Encryption

> **Status:** Phase 5 — not yet implemented.
> This document will be completed when the E2EE protocol is selected and integrated.

## Boundary

```
Sender Flutter
    ↓  encrypt with recipient public keys
ciphertext (opaque to server)
    ↓
Go backend stores + routes ciphertext
    ↓
Recipient Flutter
    ↓  decrypt with private key (device-only)
plaintext
```

The server never needs plaintext private message content.

## Protocol Decision Required (§191)

Before implementing encryption code, the following must be decided:

- [ ] Which reviewed protocol? (Signal / Double Ratchet / X3DH / PQXDH)
- [ ] Which Flutter library?
- [ ] Server-side public key bundle format
- [ ] How are device identity changes verified?
- [ ] How are prekeys replenished?
- [ ] How are multiple recipient devices handled?
- [ ] How are sender-linked devices handled?
- [ ] Key backup / recovery strategy
- [ ] Device verification UX
- [ ] Protocol version migration path

Until these are resolved, backend crypto code creates only clean data boundaries
— not homemade cryptography.

## Server-side Storage (Public Material Only)

| Material | Table | Notes |
|---|---|---|
| Device identity public key | `devices.device_public_key` | Stored at device registration |
| Signed prekey | TBD (Phase 5 migration) | Rotated periodically |
| One-time prekeys | TBD (Phase 5 migration) | Single-use; must be replenished |

Private keys **never** leave the user's device.

## Encryption Versioning

Every encrypted payload includes `encryption_version` so the format can evolve
without breaking existing messages.
