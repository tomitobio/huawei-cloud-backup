#!/bin/sh
set -e
if ! getent passwd hcb-repo >/dev/null; then
    useradd --system --home-dir /srv/hcb --shell /usr/sbin/nologin hcb-repo 2>/dev/null \
      || useradd --system --home-dir /srv/hcb --shell /sbin/nologin hcb-repo
fi
mkdir -p /srv/hcb /etc/hcb-repo
chown hcb-repo:hcb-repo /srv/hcb
chmod 700 /srv/hcb
# The configuration directory is root's; the service only reads its keys
# and certificate, through its group. In a directory of the service's, a
# compromised service could put links where root changes files here (up to
# 0.55 it was the service's, so links found below are left alone).
chown -h root:hcb-repo /etc/hcb-repo
chmod 750 /etc/hcb-repo
for f in repo.env keys cert.pem key.pem; do
    p=/etc/hcb-repo/$f
    if [ -f "$p" ] && [ ! -L "$p" ]; then
        chown -h root:hcb-repo "$p"
        chmod 640 "$p"
    fi
done
# Create the certificate (root's, readable for the service's group).
/usr/bin/hcb-repo fingerprint --config-dir /etc/hcb-repo >/dev/null || true
if command -v systemctl >/dev/null 2>&1; then
    systemctl daemon-reload || true
    systemctl enable hcb-repo.service >/dev/null 2>&1 || true
fi
echo "Huawei Cloud Backup hardened repository installed."
echo "1. Review /etc/hcb-repo/repo.env (immutability period, storage directory)"
echo "2. systemctl start hcb-repo"
echo "3. hcb-repo add-key <name>     -> access key for the Huawei Cloud Backup console"
echo "   hcb-repo fingerprint        -> certificate fingerprint for the console"
echo "4. Add a 'Hardened repository' storage target in the console, then disable SSH"
echo "   and other remote access to this server."
