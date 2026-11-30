# Quality review — Huawei Cloud Backup

> Read-only review. No code was modified for this document. It distinguishes
> **verified** capabilities (built and tested in this repository) from
> **assumed** ones (inherited or unvalidated).

## 1. Executive summary

The foundation is sound: a clean fork of the upstream project (AGPLv3) that keeps the
proven control-plane/data-plane architecture and adds a first-class Huawei OBS
storage provider. The OBS addressing defect that made the original S3 backend
fail against OBS ("Virtual host domain is required…") is fixed and covered by
unit and end-to-end tests, including a complete **backup → incremental → restore
→ verify** cycle over `obs://`.

What is **not** yet true: nothing has been validated against the *real* Huawei
Cloud (no OBS bucket, no ECS instance, no Windows host), so **no machine-recovery
or OBS-compatibility claim is supportable yet**. The new Huawei-native modules
(region matrix, IMDS, ECS/EVS client interfaces, recovery planner) are
implemented and unit-tested but are blueprints, not live integrations.

**Production readiness: NOT production-ready.** Ready for *controlled
validation* against real OBS/ECS.

## 2. Critical issues

1. **OBS compatibility unvalidated (blocker).** Tests use an in-process fake.
   Real OBS must confirm: virtual-hosted addressing, **AWS chunked-signed
   payloads** (`STREAMING-AWS4-HMAC-SHA256-PAYLOAD`, currently emitted by
   minio-go and a plausible failure point), Object Lock/WORM, version listing
   for `--as-of`, and error-code mapping. Until then, OBS is *planned*, not
   supported.
2. **No validated full-machine recovery.** Only a *plan* (`sysbackup.PlanRestore`,
   `hwcloud.PlanRecovery`) and the upstream restore code exist. The ECS recovery
   workflow has not run on a real ECS. Advertising recovery now would be wrong.
3. **Windows runtime unvalidated.** Only cross-compilation is verified. VSS,
   imaging and WinPE recovery are untested on Windows.
4. **Incremental change detection can miss changes.** Detection is size+mtime
   based; a same-size in-place change with a preserved mtime is skipped. This is
   a **potential data-loss** scenario for tools that preserve mtimes.
5. **No application quiescing for Linux file backups.** Consistent only for
   mostly-idle files; databases need native tools. A missed snapshot is a
   consistency risk, not corruption of stored data.

## 3. High-priority improvements

- Wire `obs://` and system backup jobs into the **console UI** (currently
  agent/CLI only), with encrypted storage-target credentials.
- Surface `PlanRestore` / `PlanRecovery` in the console as a **preflight** so
  operators size EVS disks before creating anything.
- Expose **backup-chain completeness** checks and block restore when a chain is
  incomplete.
- Run the real-OBS validation and record results in
  [obs-configuration.md](obs-configuration.md).

## 4. Medium-priority improvements

- Complete the **region compatibility matrix** with validated entries
  (`hwcloud.FeatureStatus`), region by region.
- Add **block-level change tracking** for raw images.
- Add **performance/storage benchmarks** (throughput, dedup ratio, OBS request
  counts) rather than anecdotes.
- Add CI that can run the hardened-repository tests (this container cannot
  unlink `chattr +i` files, so those tests fail environmentally).
- Provide SDK-backed (`huaweicloud-sdk-go-v3`) implementations of the
  `hwcloud` ECS/EVS interfaces.

## 5. Missing functionality

- Live ECS/EVS/IAM/KMS integrations (only interfaces + planner exist).
- Full recovery **execution** orchestrator (the planner produces steps; nothing
  drives the cloud).
- Console authentication via Huawei IAM federation.
- OBS lifecycle management automation.

## 6. Test-coverage assessment

| Area | Coverage | Verdict |
|---|---|---|
| OBS addressing / CRUD / range / HTTPS | unit tests (fake server inspects requests) | **good** |
| Backup → incremental → restore over `obs://` | end-to-end test | **good** |
| Restore preflight planner | unit tests | **good** |
| Region/IMDS/recovery planner | unit tests | **good** |
| Windows agent | cross-compile + vet only | **insufficient** (runtime untested) |
| Full-machine recovery on ECS | none | **missing** |
| Real OBS integration | none (no credentials) | **missing** |

Upstream contributes ~600 test functions; the new code adds OBS, planner and
hwcloud tests, all passing. No coverage regressions in the touched packages.

## 7. Production-readiness assessment

| Capability | Ready? |
|---|---|
| File backups to OBS (agent/CLI) | Close — pending real-OBS validation |
| Incremental file backups (dedup) | Yes, with the mtime caveat |
| Scheduling / retention (inherited) | Yes, with real-ECS validation pending |
| File-level restore from OBS | Yes, with real-OBS validation pending |
| Disk / full-machine recovery on ECS | **No** |
| Windows protection | **No** (runtime unvalidated) |
| Native ECS/EVS orchestration | **No** (blueprint only) |

## 8. Recommended next steps

1. Run the real-OBS validation (bucket `demos-tobio`, prefix `obs_bckp`) and
   confirm the chunked-signing question.
2. Validate the Linux full-machine **backup and restore** on a real Ubuntu 24.04
   ECS; measure throughput.
3. Choose and test the recovery environment on ECS (temporary recovery ECS +
   attached EVS is the working hypothesis).
4. Implement SDK-backed `hwcloud` clients and a recovery executor.
5. Validate Windows on real ECS.
6. Only then update the README status table and enable recovery claims.
