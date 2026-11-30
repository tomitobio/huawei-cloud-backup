# Installation

This guide installs the console (`hcb-server`) and an agent (`hcb-agent`) for
testing on Huawei Cloud ECS, with OBS as the backup storage.

## 1. Console requirements

- Linux x86-64 (Ubuntu 22.04+/Debian 12+/AlmaLinux/Rocky 9+)
- PostgreSQL 13+
- 2 vCPU, 2–4 GB RAM, 20 GB disk
- Port `8443/tcp` reachable by the agents

## 2. Install the server binary

From the [latest release](https://github.com/tomitobio/huawei-cloud-backup/releases/latest):

```sh
VER=0.2.1
curl -fLO "https://github.com/tomitobio/huawei-cloud-backup/releases/download/v${VER}/hcb-server_${VER}_linux_amd64.tar.gz"
tar xzf "hcb-server_${VER}_linux_amd64.tar.gz"
sudo install -m 0755 hcb-server /usr/local/bin/hcb-server
```

Or build from source:

```sh
git clone https://github.com/tomitobio/huawei-cloud-backup.git
cd huawei-cloud-backup
go build -o hcb-server ./cmd/hcb-server
sudo install -m 0755 hcb-server /usr/local/bin/hcb-server
```

## 3. PostgreSQL

```sh
sudo apt install -y postgresql
sudo -u postgres psql -c "CREATE USER hcb WITH PASSWORD 'choose-a-strong-password'"
sudo -u postgres psql -c "CREATE DATABASE hcb OWNER hcb"
```

## 4. Start the console

```sh
sudo mkdir -p /var/lib/hcb
sudo env \
  HCB_DB="postgres://hcb:choose-a-strong-password@localhost:5432/hcb?sslmode=disable" \
  HCB_LISTEN=":8443" \
  HCB_DATA_DIR="/var/lib/hcb" \
  HCB_PUBLIC_URL="https://<CONSOLE_PUBLIC_IP>:8443" \
  HCB_TLS_HOSTS="<CONSOLE_PUBLIC_IP>" \
  HCB_ADMIN_PASSWORD="choose-an-admin-password" \
  /usr/local/bin/hcb-server
```

Open `https://<CONSOLE_PUBLIC_IP>:8443` and sign in as `admin`. The certificate
is self-signed on first start; accept it or upload a trusted certificate under
**Settings → Certificate**.

### systemd unit

`/etc/systemd/system/hcb-server.service`:

```ini
[Unit]
Description=Huawei Cloud Backup Server
After=network-online.target postgresql.service

[Service]
Environment=HCB_DB=postgres://hcb:PASSWORD@localhost:5432/hcb?sslmode=disable
Environment=HCB_LISTEN=:8443
Environment=HCB_DATA_DIR=/var/lib/hcb
Environment=HCB_PUBLIC_URL=https://CONSOLE_HOST:8443
Environment=HCB_TLS_HOSTS=CONSOLE_HOST,10.0.0.10
ExecStart=/usr/local/bin/hcb-server
Restart=on-failure
RestartSec=3

[Install]
WantedBy=multi-user.target
```

```sh
sudo systemctl daemon-reload
sudo systemctl enable --now hcb-server
```

## 5. Configure OBS storage

**Storage → Add storage target**:

| Field | Value |
|---|---|
| Kind | S3 compatible |
| Endpoint | `obs.<region>.myhuaweicloud.com` |
| Region | `<region>` (e.g. `la-south-2`) |
| Bucket | `<bucket>` |
| Folder in bucket | e.g. `obs_bckp` |
| Access key / Secret key | IAM AK/SK |

The console tests the connection on save. See
[obs-configuration.md](obs-configuration.md) and
[iam-permissions.md](iam-permissions.md).

## 6. Install an agent

### Linux

```sh
VER=0.2.1
curl -fLO "https://github.com/tomitobio/huawei-cloud-backup/releases/download/v${VER}/hcb-agent_${VER}_linux_amd64.tar.gz"
tar xzf "hcb-agent_${VER}_linux_amd64.tar.gz"
sudo install -m 0755 hcb-agent /usr/local/bin/hcb-agent
sudo hcb-agent enroll --code "HCB1-..."
sudo hcb-agent service install
sudo systemctl enable --now hcb-agent
```

The enrollment code comes from **Agents → Create enrollment token**. It is
valid for 7 days and can enroll any number of machines.

Configuration: `/etc/hcb/agent.json`. Logs: `journalctl -u hcb-agent`.

### Windows

Download `hcb-agent_<version>_windows_amd64.zip`, unzip, and in an elevated
PowerShell:

```powershell
.\hcb-agent.exe enroll --code "HCB1-..."
.\hcb-agent.exe service install
.\hcb-agent.exe service start
```

## 7. First backup and recovery

1. **Backup jobs → New**: agent, **Linux system** or files, OBS target,
   schedule (empty = manual), retention → Save → **Run now**.
2. **Files restore:** run → **Browse files** → select paths → restore/download.
3. **Full machine:** system backup run → **Export as cloud image to OBS** →
   `image-export` run → **Create IMS image** → **Create an ECS from this
   image** (see [image-export.md](image-export.md)).

## 8. Upgrade from earlier versions

Packages and binaries are `hcb-*` since v0.2.0. Existing enrollments, configs
and repositories keep working; see
[migration-rename.md](migration-rename.md).

## Troubleshooting

| Symptom | Check |
|---|---|
| Console does not start | `journalctl -u hcb-server`; PostgreSQL URL and password |
| Agent cannot connect | ECS security group allows outbound `8443`; console URL/EIP |
| OBS connection test fails | AK/SK permissions; endpoint/region; bucket name |
| Backup fails at upload | Agent egress to `obs.<region>.myhuaweicloud.com:443` |
| Export fails | `qemu-img` installed on the worker; disk space for image + qcow2 |
