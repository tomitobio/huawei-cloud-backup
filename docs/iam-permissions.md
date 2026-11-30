# IAM permissions

Follow the principle of least privilege and **separate management permissions
from backup storage permissions**: the identity that reads ECS/EVS information
should not need bucket-write access, and the agent identity should only reach
its own backup prefix.

## Backup storage identity (agent → OBS)

Minimum OBS actions for a working repository (read/write, no WORM):

```
obs:bucket:HeadBucket          # bucket existence check
obs:bucket:GetBucketLocation   # region confirmation
obs:bucket:ListBucket          # object listing (ListObjectsV2)
obs:object:PutObject           # upload (Save)
obs:object:GetObject           # download / ranged reads (Load/LoadRange)
obs:object:DeleteObject        # retention/prune (Remove)
obs:object:GetObjectVersion    # point-in-time (--as-of) views
obs:object:DeleteObjectVersion # deleting specific versions (when applicable)
```

Add only if immutability (WORM / Object Lock) is enabled:

```
obs:bucket:GetBucketObjectLockConfiguration
obs:object:PutObjectRetention
obs:object:GetObjectRetention
```

Scope the policy to the specific bucket and, where possible, the specific
prefix (e.g. `demos-tobio/obs_bckp/*`) so one compromised host cannot read or
delete another host's backups.

### Example policy (JSON, illustrative)

```json
{
  "Version": "1.1",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": [
        "obs:bucket:HeadBucket",
        "obs:bucket:GetBucketLocation",
        "obs:bucket:ListBucket"
      ],
      "Resource": ["obs:*:*:bucket:demos-tobio"]
    },
    {
      "Effect": "Allow",
      "Action": [
        "obs:object:PutObject",
        "obs:object:GetObject",
        "obs:object:DeleteObject"
      ],
      "Resource": ["obs:*:*:object:demos-tobio/obs_bckp/*"]
    }
  ]
}
```

Validate the exact action names against the current Huawei Cloud IAM
documentation for your region before use.

## Management identity (server → ECS/EVS) — planned, Phase 4

Used only for recovery orchestration; **no bucket access**:

- ECS read: instance/disk metadata, region/AZ.
- ECS write (recovery): create/start/stop instances, attach/detach volumes.
- EVS read/write: volumes, snapshots, attach/detach.
- IAM: read-only where needed for validation.

## IMS / ECS permissions (image export → recovery)

The same AK/SK used by the storage target are used by the console for IMS/ECS:

```
ims:images:create
ims:jobs:get
ecs:servers:create
ecs:servers:get
ecs:servers:delete
vpc:*:get
```

Keep these in a separate policy from the OBS object permissions when possible.

## Environment variables (agent CLI)

```
HCB_OBS_ACCESS_KEY=...
HCB_OBS_SECRET_KEY=...
```

## Implemented vs planned

- Implemented: OBS object/bucket permissions needed by the storage layer.
- Planned: ECS/EVS/IAM management permissions (Phase 4); the concrete action
  names and resource ARNs must be validated per region.
