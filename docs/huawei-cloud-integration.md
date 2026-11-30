# Huawei Cloud integration

## Scope

Huawei Cloud Backup targets the classic IaaS model: **ECS instances backed by
EVS disks**, with **OBS** as the backup repository. Agents run **inside** the
guest OS; no hypervisor access is required.

## Services

### OBS — Object Storage Service (primary storage) — implemented
- First-class provider (`obs://`) with **mandatory virtual-hosted-style**
  bucket addressing.
- Regional endpoints: `obs.<region>.myhuaweicloud.com`.
- Region derived from the endpoint when not set explicitly.
- HTTPS by default (S3 Signature V4).
- Immutability: OBS WORM / Object Lock maps onto the engine's
  `Retainer` capability (see [obs-configuration.md](obs-configuration.md)).

### ECS — Elastic Cloud Server (implemented for recovery, Phase 4)
- Retrieve instance information and metadata (region, AZ, flavor, disks).
- Identify protected instances.
- Facilitate replacement-instance creation for recovery orchestration.
- Metadata source: ECS instance metadata service (IMDS).

### EVS — Elastic Volume Service (planned, Phase 4)
- Disk inventory and attachments.
- Create/attach/detach recovery disks.
- Restoration workflows to new EVS disks.
- Investigate EVS snapshot capabilities as a complementary incremental source.

### IAM (planned, Phase 4)
- Least-privilege policies; separate **management** permissions from **backup
  storage** permissions (see [iam-permissions.md](iam-permissions.md)).
- Optional federation/OIDC for console authentication.

### KMS (planned)
- Optional wrapping of the repository master key with Huawei KMS.

## Architecture rules for integrations

- Huawei API access lives in **isolated modules** (`internal/hwcloud`), never
  inside the backup engine.
- Official Huawei SDKs are used where appropriate
  (`huaweicloud-sdk-go-v3`, `huaweicloud-sdk-go-obs`).
- The engine depends only on the `Backend` interface and generic metadata.
- Every integration reports clear, structured errors.

## Regional compatibility

Huawei Cloud services and features can differ between regions. The initial
target region is **LA-SOUTH-2 (Santiago)**. A region compatibility matrix is a
Phase 4 deliverable; the platform must not assume an API or feature exists in
every region.

| Service / feature | LA-SOUTH-2 | Notes |
|---|---|---|
| OBS (S3 API, virtual-hosted) | To validate | target bucket `demos-tobio` |
| OBS WORM / Object Lock | To validate | availability varies by region/tier |
| ECS metadata service | To validate | |
| EVS attach/detach | To validate | |
| EVS snapshots | To validate | |

## Implemented vs planned

**Implemented:** OBS storage (provider profile, addressing, region, HTTPS,
tests).

**Planned:** console UI for OBS targets; ECS/EVS/IAM/KMS modules; region
compatibility matrix; real-bucket validation.
