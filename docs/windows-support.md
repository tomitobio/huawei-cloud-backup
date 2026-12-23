# Windows ECS support

> Phase 7. The Windows agent, VSS, disk imaging and WinPE recovery are inherited
> from the upstream project. This project adds Huawei Cloud specifics. Nothing is claimed
> as supported until validated on a real Windows ECS instance.

## Objective

Protect Windows ECS instances: full system backups, disk/volume backups,
incremental backups where supported, automated scheduling, retention, file-level
restore, and complete machine recovery — with Huawei OBS as primary storage.

## Technical approach (reuse)

| Capability | Reused component | Notes |
|---|---|---|
| Volume-consistent backup | `internal/vss` (VSS snapshot; derived from restic, BSD-2) | quiesces supported apps/volumes |
| Disk/volume imaging | `internal/imaging` (Windows NTFS imaging) | whole-disk + partitions |
| Bare-metal / new hardware | `internal/imaging` (`hardware_windows.go`) | driver adaptation |
| Recovery media | `packaging/winpe` | WinPE build script |
| Encryption helpers | `internal/winenc` | |
| Service | `cmd/hcb-agent` (`service.go`, `kardianos/service`) | runs as a Windows service |

Do **not** assume the Linux low-level backup implementation applies to Windows:
capture uses VSS + NTFS imaging, not the Linux file-system walk.

## Agent requirements

| Requirement | Implementation |
|---|---|
| Run as a Windows service | `kardianos/service` integration (reused) |
| Communicate with the Backup Server | outbound HTTPS polling, pinned fingerprint |
| Execute backup policies | agent run dispatch (files/image/vss) |
| Report progress and errors | run results + live progress |
| Handle interrupted backups | atomic repository writes; retry with backoff |
| Verify backup integrity | `check` (incl. `--read-data`) and restore tests |

## Installing the agent

On a supported Windows machine the agent is normally installed with the MSI
offered under **Agents → Downloads** in the console. If the console has no MSI
(for example a release without the Windows installer), install the agent
manually from the ZIP: download `hcb-agent_<version>_windows_amd64.zip`,
extract `agent.exe`, copy it to `C:\Program Files\hcb Agent\hcb-agent.exe` in
an elevated PowerShell, then run `enroll`, `service install` and
`service start`. The step-by-step procedure, including the enrollment code and
log paths, is in [installation.md](installation.md#windows).

## Recovery requirements (to investigate)

- Individual file restoration.
- Volume restoration.
- Full Windows system recovery.
- Recovery to a **newly created Huawei Cloud ECS**.
- Boot configuration reconstruction (BCD).
- Driver compatibility.
- Disk and partition differences (NVMe/virtio vs SATA).

Huawei Cloud specifics — ECS boot from a restored system volume, EVS
attach/detach, ISO/WinPE boot limitations — follow the same considerations as
[recovery.md](recovery.md) for Linux; the recovery environment choice must be
made after testing on real Windows ECS.

## Verification status

- **Verified here:** the Windows agent and the whole tree cross-compile for
  `GOOS=windows GOARCH=amd64` (`go build ./...`), and `go vet` passes for the
  Windows packages (`internal/vss`, `internal/imaging`, `cmd/hcb-agent`).
- **Not verified here:** any runtime behavior on Windows — VSS snapshotting,
  imaging, restore, WinPE recovery. These require a real Windows ECS instance.
- **Gate:** do not claim full Windows machine recovery until a complete
  restoration test succeeds on real Windows ECS.

## Implemented vs planned

- **Implemented (reused, cross-compiles):** Windows agent service, VSS, NTFS
  imaging, WinPE packaging.
- **Planned / to validate:** Windows ECS full-machine recovery, BCD
  reconstruction and driver adaptation validated on Huawei Cloud.
