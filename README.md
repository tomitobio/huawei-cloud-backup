# Huawei Cloud Backup

Open-source backup and disaster recovery for **Huawei Cloud ECS**, with
**Huawei Cloud OBS as primary storage**. A self-hosted alternative to Huawei
Cloud CBR for classic ECS instances, with file-level and full-machine recovery.

This project is a derivative work based on
[BackupZit](https://github.com/Max-Zit/backupzit) (AGPL-3.0). It reuses the
proven console, agent and deduplicating backup engine, and adds first-class
Huawei Cloud integration (OBS, IMS, ECS). See [NOTICE](NOTICE) and
[docs/architecture.md](docs/architecture.md).

## Status (validated 2026-11-30)

| Capability | Status |
|---|---|
| OBS storage (`obs://`, virtual-hosted addressing, regional endpoints) | **Validated on Huawei Cloud** |
| Linux full-machine backup + incremental (dedup) | **Validated on ECS** |
| File-level restore | **Validated** |
| Export system backup as qcow2 to OBS | **Validated** |
| IMS system image from the exported qcow2 | **Validated** |
| ECS creation from the IMS image + boot | **Validated** |
| Windows agent | Cross-compiles; runtime pending |
| EVS snapshots / KMS / IAM federation | Planned |

The test report with the exact environment and results is kept outside the
public repository (it contains cloud resource IDs).

## Components

```
hcb-server   management console (web UI + agent API), PostgreSQL
hcb-agent    in-guest backup agent (Linux/Windows/macOS)
hcb-repo     optional hardened write-once repository server
internal/repo     deduplicating backup engine (CDC, zstd, AES-256-GCM)
internal/backend  storage abstraction: obs://, s3://, sftp://, smb://, local
internal/hwcloud  OBS/IMS/ECS clients and recovery planning
```

The console stores metadata only. Agents poll it outbound and write backups
directly to OBS.

## Requirements

- **Console:** Linux x86-64 (Ubuntu 22.04+/Debian 12+/AlmaLinux or Rocky 9+),
  PostgreSQL 13+, 2 vCPU / 2–4 GB RAM / 20 GB disk.
- **Agent (Linux):** x86-64 or arm64; no inbound ports needed.
- **Network:** agents must reach the console on `8443/tcp` and
  `obs.<region>.myhuaweicloud.com` on `443/tcp`.
- **Huawei Cloud:** an OBS bucket (e.g. `demos-tobio`) and an IAM AK/SK with
  OBS object permissions; IMS/ECS permissions for the recovery features.

## Install the console

### 1. Download and install the binary

From the [latest release](https://github.com/tomitobio/huawei-cloud-backup/releases/latest):

```sh
VER=0.2.2
curl -fLO "https://github.com/tomitobio/huawei-cloud-backup/releases/download/v${VER}/hcb-server_${VER}_linux_amd64.tar.gz"
tar xzf "hcb-server_${VER}_linux_amd64.tar.gz"
sudo install -m 0755 hcb-server /usr/local/bin/hcb-server
```

### 2. Create the PostgreSQL database

```sh
sudo apt install -y postgresql
sudo -u postgres psql -c "CREATE USER hcb WITH PASSWORD 'choose-a-strong-password'"
sudo -u postgres psql -c "CREATE DATABASE hcb OWNER hcb"
```

### 3. Start the console

```sh
sudo mkdir -p /var/lib/hcb
sudo env \
  HCB_DB="postgres://hcb:choose-a-strong-password@localhost:5432/hcb?sslmode=disable" \
  HCB_LISTEN=":8443" \
  HCB_DATA_DIR="/var/lib/hcb" \
  HCB_PUBLIC_URL="https://<console-public-ip>:8443" \
  HCB_TLS_HOSTS="<console-public-ip>" \
  HCB_ADMIN_PASSWORD="choose-an-admin-password" \
  /usr/local/bin/hcb-server
```

Open `https://<console-public-ip>:8443` and sign in as `admin`.

A systemd unit for production:

```ini
[Unit]
Description=Huawei Cloud Backup Server
After=network-online.target postgresql.service

[Service]
Environment=HCB_DB=postgres://hcb:PASSWORD@localhost:5432/hcb?sslmode=disable
Environment=HCB_LISTEN=:8443
Environment=HCB_DATA_DIR=/var/lib/hcb
Environment=HCB_PUBLIC_URL=https://BACKUP_HOST:8443
Environment=HCB_TLS_HOSTS=BACKUP_HOST,10.0.0.10
ExecStart=/usr/local/bin/hcb-server
Restart=on-failure
RestartSec=3

[Install]
WantedBy=multi-user.target
```

### 4. Add OBS storage

In the console: **Storage → Add storage target**:

| Field | Value |
|---|---|
| Kind | S3 compatible |
| Endpoint | `obs.<region>.myhuaweicloud.com` (e.g. `obs.la-south-2.myhuaweicloud.com`) |
| Region | `la-south-2` |
| Bucket | `demos-tobio` |
| Folder in bucket | `obs_bckp` |
| Access key / Secret key | OBS AK/SK |

The console tests the connection when saving. Virtual-hosted addressing is
selected automatically for `.myhuaweicloud.com` endpoints.

### 5. Enroll an agent

In the console: **Agents → Create enrollment token** (code starts with
`HCB1-`, valid 7 days, reusable for any number of machines).

**Linux:**

```sh
VER=0.2.2
curl -fLO "https://github.com/tomitobio/huawei-cloud-backup/releases/download/v${VER}/hcb-agent_${VER}_linux_amd64.tar.gz"
tar xzf "hcb-agent_${VER}_linux_amd64.tar.gz"
sudo install -m 0755 hcb-agent /usr/local/bin/hcb-agent
sudo hcb-agent enroll --code "HCB1-..."
sudo hcb-agent service install
sudo systemctl enable --now hcb-agent
```

Config: `/etc/hcb/agent.json`. Logs: `journalctl -u hcb-agent`.

**Windows** (Windows 10, 11 and Server 2016 or newer, 64-bit):

Download `hcb-agent_<version>_windows_amd64.zip` from the [latest release](https://github.com/tomitobio/huawei-cloud-backup/releases/latest).
The archive contains `agent.exe` — the command line agent, not an installer
and not `hcb-agent.exe`. In an elevated PowerShell:

```powershell
# 1. Copy the agent where the service can read it.
New-Item -ItemType Directory -Force "C:\Program Files\hcb Agent" | Out-Null
Copy-Item "<download folder>\agent.exe" "C:\Program Files\hcb Agent\hcb-agent.exe" -Force
Unblock-File "C:\Program Files\hcb Agent\hcb-agent.exe"

# 2. Enroll the machine (code from Agents -> Create enrollment token).
cd "C:\Program Files\hcb Agent"
.\hcb-agent.exe enroll --code "HCB1-..."

# 3. Install and start the Windows service.
.\hcb-agent.exe service install
.\hcb-agent.exe service start
.\hcb-agent.exe service status
```

`service status` must print `running`. The machine appears under **Agents**
within a minute; logs are in `C:\ProgramData\HCB\agent.log`. Windows 7,
Server 2008 R2 and 2012 R2 need the legacy MSI
(`hcb-agent-<version>-x64-legacy.msi`), built with
`packaging/windows/build-msi.ps1 -Legacy`. If the console offers a regular MSI,
running it does the same and also installs the tray app. The full procedure,
including download verification and troubleshooting, is in
[docs/installation.md](docs/installation.md#windows).

### 6. First backup

**Backup jobs → New**: select the agent, **Linux system** (full machine) or
files and folders, the OBS storage target, a schedule (empty = manual) and
retention. Save and **Run now**. The first run stores all data; later runs are
incremental (content-defined chunking + dedup).

### 7. Recovery

- **Files:** open a run → **Browse files** → download or restore selected
  paths into a folder or the original location.
- **Full machine:** open a **system backup** run → **Export as cloud image to
  OBS** → on the resulting `image-export` run **Create IMS image** → when the
  image is active, **Create an ECS from this image**. First boot runs
  cloud-init to keep the restored hostname and disable the inherited backup
  agent.

The exact procedure is in [docs/image-export.md](docs/image-export.md) and
[docs/recovery.md](docs/recovery.md).

## Build from source

```sh
git clone https://github.com/tomitobio/huawei-cloud-backup.git
cd huawei-cloud-backup
go build ./cmd/...
sudo install -m 0755 hcb-server hcb-agent hcb-repo /usr/local/bin/
```

Development console with a private embedded PostgreSQL:

```sh
./hcb-server --dev-embedded-db --data-dir ./hcdata --dev-http 127.0.0.1:8080
```

> `--dev-http` only accepts a loopback address; use the HTTPS listener (`:8443`)
> for remote access.

## Configuration (environment)

| Variable | Purpose |
|---|---|
| `HCB_DB` | PostgreSQL URL |
| `HCB_LISTEN` | HTTPS listen address (default `:8443`) |
| `HCB_PUBLIC_URL` | URL agents use to reach the console |
| `HCB_DATA_DIR` | console data (certificate, secrets key, downloads) |
| `HCB_TLS_HOSTS` | names/IPs for the self-signed certificate |
| `HCB_ADMIN_PASSWORD` | initial admin password (first start) |

Legacy `BACKUPZIT_*` variables and old paths are still accepted; see
[docs/migration-rename.md](docs/migration-rename.md).

## Upgrade notes

- Packages/binaries are named `hcb-*` since **v0.2.0**.
- The console database, secrets key and OBS repository format are unchanged.
- Existing agents keep their enrollment; the agent falls back to
  `/etc/backupzit/agent.json` when `/etc/hcb/agent.json` does not exist yet.

## Security

- Change the initial admin password immediately.
- Use HTTPS; the console generates a self-signed certificate or accepts one
  under **Settings → Certificate**.
- Restrict OBS credentials to the bucket/prefix used for backups
  ([docs/iam-permissions.md](docs/iam-permissions.md)).
- The console is an AGPL network service: if you offer it to others, publish
  the corresponding source (AGPL §13).

## Documentation

- [docs/architecture.md](docs/architecture.md)
- [docs/installation.md](docs/installation.md)
- [docs/obs-configuration.md](docs/obs-configuration.md)
- [docs/image-export.md](docs/image-export.md)
- [docs/recovery.md](docs/recovery.md)
- [docs/security.md](docs/security.md)
- [docs/iam-permissions.md](docs/iam-permissions.md)
- [docs/huawei-cloud-integration.md](docs/huawei-cloud-integration.md)
- [docs/roadmap.md](docs/roadmap.md)
- [docs/migration-rename.md](docs/migration-rename.md)

## License and attribution

Licensed under the **GNU AGPLv3**. This is a derivative work of
[BackupZit](https://github.com/Max-Zit/backupzit). The original copyright,
license and third-party notices are preserved in [LICENSE](LICENSE),
[NOTICE](NOTICE) and [THIRD_PARTY_LICENSES.txt](THIRD_PARTY_LICENSES.txt).

"Huawei" and "Huawei Cloud" are trademarks of Huawei Technologies Co., Ltd.
This project is not affiliated with or endorsed by Huawei.
