# Linux ECS backup

> Phase 4. The engine and agent paths are inherited from the upstream project and are now
> proven end-to-end against Huawei OBS by an automated test. Features below are
> marked **implemented** only when built and tested; items requiring a real ECS
> are marked **to validate**.

## Objective

Protect classic Huawei Cloud ECS instances with an agent installed **inside the
OS**. No hypervisor access is required. Full-machine and incremental backups
are written to Huawei OBS.

## Full-machine backup

The Linux system backup captures, from a single snapshot:

- **disk layout** — disks, partitions, sizes, boot flags;
- **every local file system** (mounted locally, excluding pseudo/remote ones);
- **operating system files** and **system configuration**;
- **bootloader data** (as part of `/boot` and the disk layout);
- **application** and **user data** under the file systems.

Implementation (reused): `internal/sysbackup` captures the layout and then walks
`/` with `archiver` (`OneFileSystem`, extra mounts for other local file
systems). The layout is stored in the snapshot's `System` field so a later
restore can recreate partitions and file systems.

Command:

```sh
./hcb-agent system-backup --repo "$REPO"       # back up all file systems + layout
./hcb-agent system-show   --repo "$REPO" latest
```

## Incremental backups

Chosen strategy (reused, no new technology):

1. **Content-defined chunking** (Rabin, ~1 MiB average) → chunks identified by
   the SHA-256 of their content.
2. **Deduplication** across files, snapshots and machines that share the
   repository — identical data is stored once.
3. **Changed-file detection** against the parent snapshot (size + mtime): an
   unchanged file is skipped; a changed file is re-read, but only *new* chunks
   are uploaded.
4. **zstd compression** when it makes a blob smaller.
5. **Snapshot chains**: every snapshot is a full, independent restore point
   whose parent links give the incremental chain; restore resolves the chain.

Evidence (automated): the OBS end-to-end test backs up a tree, modifies one
file and adds one, then backs up again:

```
sn1: Files:310 Bytes:49629912 BytesAdded:49710910 BytesStored:45052418
sn2: Files:280 FilesNew:1 FilesChanged:1 FilesSkipped:278
     BytesRead:31457291 BytesAdded:2169657 BytesStored:2165533
```

The second run read only the changed file and added ~2.1 MB for a 7-byte
in-place change to a 30 MB file — dedup + chunking working as designed. Both
snapshots then restored byte-for-byte.

### Limitations

- **Change detection is size+mtime based.** A file modified in place with the
  same size and a preserved mtime would be skipped. Block-level change tracking
  (a bitmap/checksum index for raw images) is planned, not implemented.
- **Consistency:** the file walk is not application-quiesced. For databases use
  native tools (SQL Server/PostgreSQL/MySQL integrations exist upstream). A
  freeze/thaw hook for applications is planned.
- **Recovery dependencies:** restore needs the whole chain; incomplete chains
  are detected but the chain is not self-contained per snapshot.

## Scheduling

Centralised in the console (reused `scheduler.go`, cron-style; 20 s tick):

- daily / weekly / monthly schedules;
- full and incremental policies;
- configurable **retention** per job (daily/weekly/monthly);
- **manual** execution from the console or the agent.

Retention is applied by the agent after a backup (`internal/agent/retention.go`)
using per-job tags.

## Agent requirements

| Requirement | Implementation |
|---|---|
| Secure server communication | outbound HTTPS polling, pinned fingerprint |
| Execute assigned policies | `internal/agent` run dispatch (`system` / files jobs) |
| Report execution status | run results + live progress to the console |
| Handle interruption | run re-claim, stale-run detection, agent restart safety |
| Resume / safely retry | repository atomic writes; retry with backoff |
| Report storage consumption | repository usage reported to the console |
| Validate completed backups | `check` (incl. `--read-data`) and restore tests |

## Testing

**Automated (passing):** full backup → restore → compare, incremental backup →
restore both snapshots, partial restore, integrity check, all over `obs://`
(see `internal/e2e/obs_e2e_test.go`).

**To validate on real ECS (Ubuntu 24.04):**
1. full machine backup of the ECS;
2. incremental after modifying files;
3. scheduling end-to-end;
4. retention;
5. integrity (`--read-data`);
6. file recovery;
7. **complete chain recovery** — not complete until a real restore succeeds.

## Performance and storage considerations

- **Chunking:** 512 KiB–8 MiB, ~1 MiB average → good dedup on similar data.
- **Pack files:** ~16 MiB; uploads are single PUTs (≤5 GiB), which keeps
  uploads atomic. No multipart, per design.
- **Compression:** zstd; compressible data shrinks substantially (example:
  200 KB of repeated text compressed).
- **Dedup:** unchanged blocks cost nothing on later runs.
- **Uploads:** parallel uploads on object stores; retried with backoff.
- **OBS cost model:** storage = deduplicated size; requests = packs + index;
  use a private endpoint to avoid egress where applicable.
- **Throughput:** bound by OBS upload bandwidth of the ECS; the agent limits
  upload speed per job if configured.

## Implemented vs planned

- **Implemented:** full-machine capture (layout + file systems), incremental
  dedup/chunking, scheduling, retention, agent run handling, integrity check,
  restore — proven end-to-end over `obs://` with a fake OBS server.
- **To validate:** real ECS (Ubuntu 24.04) backup, schedule, retention and a
  complete restore.
- **Planned:** block-level change tracking for images, application quiescing,
  console UI wiring for system jobs.
