# Technical rename and migration

Version **0.2.0** renames the technical identifiers from the upstream names to
`hcb-*`. The old names keep working where the software can detect them, so an
upgrade does not lose enrollments or configuration.

## Name map

| Before | After |
|---|---|
| `backupzit-agent` (binary, package, service) | `hcb-agent` |
| `backupzit-server` | `hcb-server` |
| `backupzit-repo` | `hcb-repo` |
| `backupzit-tray` | `hcb-tray` |
| `BACKUPZIT_*` environment variables | `HCB_*` |
| `/etc/backupzit/agent.json` | `/etc/hcb/agent.json` |
| `/var/lib/backupzit` | `/var/lib/hcb` |
| `C:\ProgramData\backupzit` | `C:\ProgramData\HCB` |
| `/Library/Application Support/BackupZit` | `/Library/Application Support/HCB` |
| `com.backupzit.*` (macOS) | `com.hcb.*` |
| `bz_session` cookie | `hcb_session` |
| `BZ1-...` enrollment code | `HCB1-...` |
| `bzr_...` hardened-repository key | `hcb_...` |
| `BZBACKUP*` USB labels | `HCBBACKUP*` |

## Compatibility built into 0.2.0

- **Environment:** on startup `hcb-server`, `hcb-agent` and `hcb-repo` copy any
  `BACKUPZIT_*` variable to `HCB_*` when the new name is not set.
- **Agent configuration:** if `/etc/hcb/agent.json` does not exist but
  `/etc/backupzit/agent.json` does, the old path is used. The same applies to
  the Windows and macOS paths.
- **Enrollment codes:** `HCB1-...` is generated; `BZ1-...` codes are still
  accepted.
- **Hardened repository keys:** `hcb_...` keys are generated; `bzr_...` keys
  are still accepted.
- **Sessions:** after the cookie rename, users sign in once more.

## Upgrading an agent

1. Install the new `hcb-agent` package (or replace the binary).
2. Enroll if the configuration was not found:
   `sudo hcb-agent enroll --code "HCB1-..."`.
3. Install/start the new service:
   ```sh
   sudo hcb-agent service install
   sudo systemctl enable --now hcb-agent
   sudo systemctl disable --now backupzit-agent   # old unit, if present
   ```
4. Move the configuration to the new path when convenient:
   ```sh
   sudo mkdir -p /etc/hcb
   sudo mv /etc/backupzit/agent.json /etc/hcb/agent.json
   sudo chmod 600 /etc/hcb/agent.json
   ```

## Upgrading the console

1. Install the new `hcb-server` package.
2. Move `/etc/backupzit/server.env` to `/etc/hcb/server.env` and rename its
   `BACKUPZIT_*` keys to `HCB_*` (or leave them: the compatibility layer
   accepts the old names).
3. Start `hcb-server`; the database and secrets key are unchanged.
4. The default data directory changes to `/var/lib/hcb`; if the old
   `/var/lib/backupzit` exists it is used until it is moved.

## What is not renamed

The repository format, snapshot IDs and object names on OBS do not change.
Existing backups remain readable and restorable.

Legal attribution to the upstream AGPL project stays in `LICENSE`, `NOTICE`
and `README.md`.
