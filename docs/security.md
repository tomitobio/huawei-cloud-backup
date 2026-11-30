# Security

## Data protection

- **Encryption at rest:** repositories seal every blob, pack header, index and
  snapshot with AES-256-GCM under a random master key; the key is wrapped with
  an Argon2id-derived key from the recovery key. Encryption is inherited from
  the engine.
- **Integrity:** objects are content-addressed by SHA-256 and verified on every
  read; uploads send `Content-MD5` and re-check the stored size.
- **Transport:** OBS is used over **HTTPS** (S3 Signature V4) by default.

## Immutability (ransomware resistance)

- OBS WORM / Object Lock maps onto the engine's `Retainer` capability; locks can
  be extended, never shortened.
- **Not yet validated** on a real OBS bucket — treat immutability as planned
  until validated (see [obs-configuration.md](obs-configuration.md)).

## Identity and access

- Separate **management** from **backup storage** permissions
  ([iam-permissions.md](iam-permissions.md)).
- Scope storage credentials to a single bucket/prefix.
- Store credentials encrypted at rest in the console (inherited); avoid
  embedding them in scripts.
- Never commit credentials; rotate keys regularly.

## Console security (inherited from the upstream project)

- Session-based auth, role-based access control, TOTP two-factor, optional
  LDAP/SAML/OIDC, login guard, four-eyes approvals, tamper-evident audit log,
  signed self-updates.
- `SECURITY.md` describes the upstream security process and testing regime.

## Network

- Agents poll the console outbound; no inbound ports are required on protected
  hosts.
- Trust is established by pinned certificate fingerprint at enrollment.
- Prefer OBS **private endpoints** to keep backup traffic off the public
  internet where available.

## AGPL obligations

This is an AGPLv3 derivative of the upstream project. If you offer it as a network
service, you must offer the Corresponding Source to your users (AGPL §13). See
[LICENSE](../LICENSE) and [NOTICE](../NOTICE).

## Implemented vs planned

- **Implemented:** OBS over HTTPS; credential handling in the storage layer.
- **Planned:** OBS WORM validation; KMS key wrapping; IAM federation.
