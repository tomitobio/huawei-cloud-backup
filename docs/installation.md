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
VER=0.2.2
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
VER=0.2.2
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

Supported: Windows 10, 11 and Windows Server 2016 or newer, 64-bit. Windows 7
SP1, Server 2008 R2 SP1 and 2012 R2 need the legacy MSI
(`hcb-agent-<version>-x64-legacy.msi`), built with
`packaging/windows/build-msi.ps1 -Legacy`.

#### From the console (MSI)

When the console offers the Windows installer, download
`hcb-agent-<version>-x64.msi` under **Agents → Downloads**, run it and paste
the enrollment code when the installer asks. For a silent installation:

```powershell
msiexec /i hcb-agent-<version>-x64.msi /qn ENROLLCODE="HCB1-..."
```

#### Manually, from the ZIP

Use this when no MSI is available, for example in a release without the
Windows installer. The release ZIP contains `agent.exe`, the command line
agent; it is neither an installer nor named `hcb-agent.exe`.

1. On the Windows machine, download
   `hcb-agent_<version>_windows_amd64.zip` from the [latest
   release](https://github.com/tomitobio/huawei-cloud-backup/releases/latest)
   and extract it. The archive contains one file, `agent.exe`.

2. Open PowerShell as Administrator and copy it to a folder the service can
   read, renaming it to `hcb-agent.exe`:

   ```powershell
   New-Item -ItemType Directory -Force "C:\Program Files\hcb Agent" | Out-Null
   Copy-Item "<download folder>\agent.exe" "C:\Program Files\hcb Agent\hcb-agent.exe" -Force
   Unblock-File "C:\Program Files\hcb Agent\hcb-agent.exe"
   ```

3. Enroll the machine with the code from **Agents → Create enrollment token**:

   ```powershell
   cd "C:\Program Files\hcb Agent"
   .\hcb-agent.exe enroll --code "HCB1-..."
   ```

4. Install and start the Windows service:

   ```powershell
   .\hcb-agent.exe service install
   .\hcb-agent.exe service start
   .\hcb-agent.exe service status
   ```

   `service status` must print `running`.

5. The machine appears under **Agents** within a minute. Logs are in
   `C:\ProgramData\HCB\agent.log`; enrollment errors are also written to
   `C:\ProgramData\HCB\enroll-error.log`.

Optional: verify the download against the release's `SHA256SUMS`:

```powershell
Get-FileHash "<download folder>\hcb-agent_<version>_windows_amd64.zip" -Algorithm SHA256
```

The ZIP installs only the command line agent (there is no tray app). An MSI,
when the console offers one, installs the same service plus `hcb-tray.exe`.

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
| Windows agent does not enroll | `C:\ProgramData\HCB\agent.log` and `enroll-error.log`; outbound `8443` allowed; enrollment code not expired |
| Windows service does not start | Run `service install` from an elevated PowerShell; check that `C:\Program Files\hcb Agent\hcb-agent.exe` exists and `Get-Service hcb-agent` |
| OBS connection test fails | AK/SK permissions; endpoint/region; bucket name |
| Backup fails at upload | Agent egress to `obs.<region>.myhuaweicloud.com:443` |
| Export fails | `qemu-img` installed on the worker; disk space for image + qcow2 |
