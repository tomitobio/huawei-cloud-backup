# Huawei Cloud Backup

An open-source backup and disaster-recovery platform designed for **Huawei
Cloud**, with **Huawei Cloud OBS as its primary storage backend**. It targets
customers running classic **ECS** instances who want a self-hosted alternative
to Huawei Cloud CBR.

> Working name. See [Naming and trademarks](#naming-and-trademarks).

This project is a **derivative work based on
[BackupZit](https://github.com/Max-Zit/backupzit)** (AGPL-3.0). It reuses
BackupZit's proven architecture — a management console, in-guest agents, and a
storage-agnostic deduplicating backup engine — and adds first-class Huawei Cloud
integration. See [NOTICE](NOTICE) and [docs/architecture.md](docs/architecture.md).

## Status

This repository is at the **foundation stage**. The table below follows the
project rule: a feature is only marked *implemented* when it is built **and**
tested. Recovery features are not advertised as supported until validated on
real Huawei Cloud ECS instances.

| Capability | Status |
|---|---|
| Storage abstraction with provider profiles | **Implemented** |
| Huawei Cloud OBS backend (`obs://`, virtual-hosted addressing) | **Implemented** (unit/integration tests against a fake OBS server) |
| OBS addressing fix (virtual-hosted style) | **Implemented** |
| Regional OBS endpoint / region derivation | **Implemented** |
| HTTPS preserved by default for OBS | **Implemented** |
| Project identity, module rename, docs | **Implemented** |
| Linux full-machine backup engine (layout + file systems) | **Implemented** (inherited) + e2e verified over `obs://` |
| Incremental backups (dedup + changed-file detection) | **Implemented**, e2e verified (dedup proven) |
| Restore preflight planner (sizes partitions for a target disk) | **Implemented** (unit-tested) |
| Export a system backup as a qcow2 image to OBS, from the console | **Implemented** (native OBS client or `obsutil`) |
| Create an IMS system image and an ECS from that export, from the console | **Implemented** (API wired; real-cloud validation pending) |
| Huawei Cloud module (region matrix, ECS IMDS, ECS/EVS interfaces, recovery planner) | **Implemented** (unit-tested; no live API calls) |
| Windows agent | **Cross-compiles** for Windows; runtime unvalidated |
| Linux ECS recovery / DR on real hardware | Planned / to validate (Phase 5) |
| Live ECS / EVS / IAM / KMS integration | Planned (Phase 6) |
| Windows ECS runtime backup & recovery | Planned (Phase 7) |
| Validation against *real* Huawei OBS | Pending — requires credentials |

## Architecture at a glance

```
      ┌──────────────────────────────┐
      │  Backup Server (console)     │   web UI, agents, jobs, schedules,
      │  Go + PostgreSQL             │   retention, storage, reporting, recovery
      └──────────────▲───────────────┘
                     │  agents poll outbound; write directly to storage
      ┌──────────────┴───────────────┐
      │  Backup Agent (in the ECS)   │   machine/disk backups, incremental,
      │  Go service                  │   compression, integrity, restore
      └──────────────┬───────────────┘
                     ▼
      ┌──────────────────────────────┐
      │  Storage Backend             │   Huawei Cloud OBS (primary)
      │  obs://  (modular)           │   + generic S3, SFTP, SMB, local, ...
      └──────────────────────────────┘
```

Three components, cleanly separated (server / agent / storage). The backup
engine never talks to infrastructure APIs directly; Huawei Cloud integrations
live in isolated modules. See [docs/architecture.md](docs/architecture.md).

## Quick start (as available today)

The OBS storage layer is usable now through the agent CLI:

```sh
# Build
go build ./cmd/hcb-agent ./cmd/hcb-server

# Create a repository directly in OBS (virtual-hosted addressing is automatic)
export HCB_OBS_ACCESS_KEY=...
export HCB_OBS_SECRET_KEY=...
./hcb-agent init --repo "obs://obs.la-south-2.myhuaweicloud.com/demos-tobio/obs_bckp"
./hcb-agent backup --repo "obs://obs.la-south-2.myhuaweicloud.com/demos-tobio/obs_bckp" /etc
```

> Note: console-level storage target configuration for `obs://` (so it can be
> chosen in the web UI) is planned; today `obs://` is reachable through the
> agent/CLI and the storage layer.

## Repository layout

```
cmd/hcb-server     management console + agent API
cmd/hcb-agent      backup agent (Linux/Windows/macOS)
cmd/hcb-repo       hardened write-once repository server
internal/repo      deduplicating backup engine (chunking, packs, crypto)
internal/backend   storage abstraction (adds obs:// + S3 provider profiles)
internal/hwcloud   (planned) ECS/EVS/IAM/OBS integrations
docs/              project documentation
```

## Documentation

- [docs/architecture.md](docs/architecture.md)
- [docs/roadmap.md](docs/roadmap.md)
- [docs/huawei-cloud-integration.md](docs/huawei-cloud-integration.md)
- [docs/obs-configuration.md](docs/obs-configuration.md)
- [docs/image-export.md](docs/image-export.md)
- [docs/migration-rename.md](docs/migration-rename.md)
- [docs/iam-permissions.md](docs/iam-permissions.md)
- [docs/installation.md](docs/installation.md)
- [docs/security.md](docs/security.md)
- [docs/recovery.md](docs/recovery.md)

## License and attribution

Licensed under the **GNU AGPLv3** (inherited from BackupZit). Because this is a
derivative work:

- the project must remain AGPLv3 and its source must be offered to users of the
  network service (AGPL §13);
- the original copyright and license notices are preserved (see [LICENSE](LICENSE),
  [NOTICE](NOTICE), [THIRD_PARTY_LICENSES.txt](THIRD_PARTY_LICENSES.txt)).

## Naming and trademarks

"Huawei" and "Huawei Cloud" are trademarks of Huawei Technologies Co., Ltd.
This project is **not affiliated with or endorsed by Huawei**. The name is used
descriptively pending a final product name.
