# Architecture

## Overview

Huawei Cloud Backup is organised into three independent components with a clean
separation of duties:

| Component | Binary | Responsibility |
|---|---|---|
| **Backup Server** | `hcb-server` | Centralised web UI, agent management, scheduling, retention, storage configuration, monitoring/reporting, recovery orchestration |
| **Backup Agent** | `hcb-agent` | In-guest machine/disk backups, incremental processing, compression, integrity verification, transfer, restore |
| **Storage Backend** | (library) | Modular object storage; Huawei Cloud OBS is the primary provider |

The design inherits the upstream project's **control-plane / data-plane split**:

- The server stores **metadata only** (PostgreSQL) and never proxies backup
  bytes.
- Agents poll the server outbound (no inbound ports needed on protected hosts)
  and write backups **directly** to the storage backend.
- Trust is established at enrollment via a pinned certificate fingerprint.

```
browser ──HTTPS──► hcb-server ──metadata──► PostgreSQL
                       ▲
                       │ poll (outbound)  ┌──────────────┐
        hcb-agent (ECS)└──────────────────►│  Huawei OBS  │◄── direct writes
        hcb-agent (on-prem) ───────────────►│  obs://      │
                                            └──────────────┘
```

## Modules (current)

```
cmd/hcb-server     console entry point
cmd/hcb-agent      agent entry point
cmd/hcb-repo       hardened repository entry point (optional)
internal/repo      backup engine: content-defined chunking, pack files,
                   index, JSON snapshots, zstd, AES-256-GCM, prune/repair
internal/backend   storage abstraction:
                     Backend interface (Save/Load/LoadRange/Size/List/Remove)
                     optional DirRemover, Retainer (immutability)
                     providers: local, sftp, s3, obs (Huawei), smb, azure,
                                usb, hardened
                     s3provider.go: per-provider profiles
internal/agent     agent runtime: enroll, poll, execute runs, update
internal/server    console: HTTP, templates, i18n, REST API, scheduler, auth
internal/archiver  filesystem capture
internal/restorer  filesystem restore
internal/imaging   disk image backup/restore
internal/sysbackup Linux whole-system capture/restore
internal/vss       Windows VSS snapshots
internal/hwcloud   (planned) native Huawei ECS/EVS/IAM helpers
```

## Storage provider profiles

Provider differences are isolated in `internal/backend/s3provider.go`
(`S3Profile`). The generic S3 code stays unchanged; a profile only selects
behavior such as:

- **bucket addressing style** — Huawei OBS requires **virtual-hosted style**
  (`https://<bucket>.<endpoint>/<key>`); the generic profile keeps minio-go's
  default;
- **region derivation** — `obs.<region>.myhuaweicloud.com` → `la-south-2`;
- **immutability mechanism** — Object Lock vs OBS WORM;
- **scheme** — `s3://` vs `obs://`.

This satisfies the design principle *"keep the generic S3 abstraction, add
explicit provider-specific configuration"*: no Huawei checks are scattered
through the application.

## Design principles

- **Modular** — server, agent and storage are separate binaries/packages.
- **Huawei-first** — OBS is a first-class provider, not a special case.
- **Few dependencies** — reuse upstream libraries (minio-go, pgx, restic
  chunker) rather than adding new ones unnecessarily.
- **No engine↔infrastructure coupling** — the engine only knows the
  `Backend` interface; Huawei API integrations live in `internal/hwcloud`.
- **Maintainable/testable** — provider logic is unit-tested with a fake OBS
  server that inspects generated requests.

## Implemented vs planned

**Implemented:** storage abstraction, OBS profile, `obs://` scheme,
virtual-hosted addressing, regional endpoint/region derivation, HTTPS default,
tests, project identity/docs.

**Planned:** console UI for OBS storage targets; Linux full-machine backup
(Phase 4); recovery/DR (Phase 5); native ECS/EVS/IAM (Phase 6); Windows ECS
(Phase 7); real-bucket validation.
