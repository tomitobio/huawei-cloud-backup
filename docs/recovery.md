# Recovery

> Recovery is a **planned** capability (Phases 5 and beyond). Nothing here is
> advertised as supported until validated on real Huawei Cloud ECS instances.

## Recovery levels

### Level 1 — File recovery
- Browse available backups/snapshots.
- Select individual files and directories.
- Download/restore to a target path or the original location.
- Preserve permissions and ownership where possible.

### Level 2 — Disk recovery
- Restore complete disk images.
- Preserve partition structures.
- Validate disk integrity before/after restore.
- Support restoration to **new EVS disks**.

### Level 3 — Full machine recovery
Intended workflow for replacing an unavailable ECS:

1. The ECS instance becomes unavailable.
2. The administrator creates a replacement ECS.
3. A recovery environment is started.
4. The recovery environment connects to the backup repository (OBS).
5. Backup metadata is retrieved from OBS.
6. The required backup chain is downloaded.
7. Disk and partition structures are reconstructed.
8. The operating system is restored.
9. The bootloader configuration is repaired if necessary.
10. The new ECS is prepared for startup.
11. The administrator validates the recovered machine.

## Recovery environment (to be selected)

Candidate approaches, to be evaluated and chosen for reliability on Huawei
Cloud:

- Bootable recovery ISO (limited by ECS boot capabilities).
- **Temporary recovery ECS** with the target **EVS disks attached** (working
  hypothesis).
- Rescue environment using attached EVS disks.
- Offline disk reconstruction.

## Huawei Cloud considerations

Do **not** assume physical-server or VMware recovery applies to ECS. Must
investigate: ECS boot capabilities; EVS attach/detach; ISO boot limitations;
temporary-ECS recovery; disk resizing; different ECS flavors; NIC changes;
Linux driver compatibility; bootloader reconstruction.

## Reliability requirements

- Verify backup integrity **before** restoration.
- Detect incomplete backup chains.
- Report recovery progress.
- Handle interrupted recovery.
- Never modify original backup objects.
- Maintain detailed recovery logs.

## Testing

Perform real restoration tests on Huawei Cloud ECS, at both file and
full-machine levels. Document all limitations. Full-machine recovery is not
claimed as supported until a complete restoration test succeeds.

## Implemented vs planned

- **Implemented:** the restore *engine* (file-level restore from a snapshot) is
  inherited and usable from the agent CLI; `obs://` repositories are restorable
  like any other backend.
- **Planned:** disk-image restore to EVS; full-machine reconstruction on ECS;
  recovery environment; automated recovery tests.
