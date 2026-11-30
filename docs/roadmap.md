# Roadmap

Phases are ordered by dependency. Nothing is marked *done* until it is built and
tested; recovery features additionally require validation on real Huawei Cloud
ECS instances.

## Phase 0 — Foundation and legal ✅
- Fork the upstream project (AGPLv3), preserve attribution and license notices.
- Rename module identity and binary entry points.
- Establish CI and documentation skeleton.

## Phase 1 — Storage: Huawei OBS ✅ (implemented, real-bucket validation pending)
- Provider profile abstraction (`S3Profile`).
- `obs://` scheme with virtual-hosted addressing.
- Regional endpoint + region derivation.
- HTTPS preserved by default.
- Automated tests with a fake OBS server.
- **Pending:** validation against a real OBS bucket (needs credentials).

## Phase 2 — Linux ECS full-machine backup 🚧

*Status:* core implemented and e2e-verified over `obs://`; real-ECS validation pending.
- Full-machine capture (disk/layout/bootloader/OS/config/app/user data).
- Incremental backups (dedup + changed-file detection; optional block bitmap).
- Centralised scheduling: daily/weekly/monthly, full/incremental, retention,
  manual runs.
- Agent: interruption handling, resume/retry, storage-consumption reporting,
  integrity validation.
- **Gate:** a backup must be successfully restored before this phase is done.

## Phase 3 — Linux recovery and disaster recovery 🚧

*Status:* restore engine inherited; restore **preflight planner** implemented and unit-tested (`internal/sysbackup/plan.go`); ECS recovery procedure planned.
- Level 1 file recovery; Level 2 disk recovery (to new EVS disks);
  Level 3 full-machine reconstruction on a replacement ECS.
- Recovery environment selection (temporary recovery ECS + attached EVS as the
  working hypothesis).
- Integrity verification, incomplete-chain detection, progress reporting,
  detailed logs, immutable source objects.
- **Gate:** validated on real Huawei Cloud ECS. Not advertised as supported
  until then.

## Phase 4 — Huawei Cloud native integration 🚧

*Status:* `internal/hwcloud` module implemented (region matrix, ECS IMDS reader, ECS/EVS client interfaces, recovery planner) and unit-tested; live SDK clients and execution pending.
- ECS API (instance info, metadata, region/AZ, replacement orchestration).
- EVS API (disk info, create/attach/detach, recovery workflows, snapshots).
- IAM (least privilege; separate management vs storage permissions).
- OBS depth (versioning, lifecycle, immutability, consumption).
- Region compatibility matrix (target: LA-SOUTH-2).

## Phase 5 — Windows ECS backup and recovery 🚧

*Status:* agent cross-compiles for Windows and vets clean; runtime unvalidated.
- Windows agent service; VSS-consistent backups; disk/volume imaging;
  file restore; full Windows recovery to a new ECS.
- **Gate:** complete restoration test on real Windows ECS before claiming
  full-machine recovery.

## Phase 6 — Quality review ✅

*Status:* see [quality-review.md](quality-review.md).
Read-only review of integrity, incremental consistency, recovery reliability,
OBS compatibility, agent stability, scheduling, retention, storage efficiency,
security, error handling, performance, documentation accuracy, regional
compatibility. Output: executive summary + prioritised issues + readiness
assessment.

## Legend
✅ done · 🚧 in progress · ⏳ planned
