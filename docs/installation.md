# Installation

> This project is at the foundation stage. The storage layer (OBS) is usable
> from the agent CLI today; console packaging, systemd units and appliance
> images are inherited from the upstream project and are being rebranded (planned).

## Prerequisites

- Go 1.27 (build from source).
- For the agent: a Linux ECS instance (Ubuntu 24.04 validated target) or another
  Linux host, plus network access to the OBS endpoint.
- OBS bucket and credentials (see [obs-configuration.md](obs-configuration.md)
  and [iam-permissions.md](iam-permissions.md)).

## Build from source

```sh
git clone <this-repo>
cd huawei-cloud-backup
go build ./cmd/hcb-server ./cmd/hcb-agent ./cmd/hcb-repo
```

## Verify the OBS storage layer

```sh
export HCB_OBS_ACCESS_KEY=...
export HCB_OBS_SECRET_KEY=...
export REPO="obs://obs.la-south-2.myhuaweicloud.com/demos-tobio/obs_bckp"

./hcb-agent init      --repo "$REPO"
./hcb-agent backup    --repo "$REPO" /etc
./hcb-agent snapshots --repo "$REPO"
./hcb-agent check     --repo "$REPO" --read-data
./hcb-agent restore   --repo "$REPO" --target /tmp/restore latest
```

## Run the console

```sh
# Development / evaluation (private embedded PostgreSQL, plain HTTP on localhost)
./hcb-server --dev-embedded-db --data-dir ./hcdata --dev-http 127.0.0.1:8080
```

Production deployment on ECS, packages (deb/rpm), systemd units and the
appliance image are inherited from the upstream project and will be adapted/rebranded in a
later phase.

## Deploy and validate on Huawei Cloud ECS

1. Create a Linux ECS (Ubuntu 24.04), reachable to
   `obs.<region>.myhuaweicloud.com:443`.
2. Install the agent (build from source or from a package).
3. Configure OBS credentials and the repository location.
4. Run the verification sequence above.
5. Confirm in OBS access logs that requests are **virtual-hosted** and **HTTPS**.
6. Record the result; treat OBS as supported only after this passes.

## Environment variables

| Variable | Purpose |
|---|---|
| `HCB_OBS_ACCESS_KEY` | OBS access key |
| `HCB_OBS_SECRET_KEY` | OBS secret key |
| `HCB_LISTEN` | console listen address |
| `HCB_DB` | PostgreSQL URL (console) |
| `HCB_PUBLIC_URL` | URL agents use to reach the console |
| `HCB_DATA_DIR` | console data directory |

## Implemented vs planned

- **Implemented:** build from source; agent CLI with `obs://`; console dev mode.
- **Planned:** OBS storage target in the console UI; deb/rpm/systemd/appliance
  packaging rebranded for ECS; ECS/EVS automation (Phase 4).
