#!/bin/sh
set -e
if ! getent passwd hcb >/dev/null; then
    useradd --system --home-dir /var/lib/hcb --shell /usr/sbin/nologin hcb 2>/dev/null \
      || useradd --system --home-dir /var/lib/hcb --shell /sbin/nologin hcb
fi
mkdir -p /var/lib/hcb/dist /var/lib/hcb/update
chown -R hcb:hcb /var/lib/hcb
chmod 750 /var/lib/hcb
# Offer the bundled agent installers for download (keeps older ones). The
# folder is the service's: each file is removed first and created anew
# (exclusively), so root never writes through a link placed there.
if [ -d /usr/share/hcb/dist ]; then
    cp --remove-destination /usr/share/hcb/dist/* /var/lib/hcb/dist/ 2>/dev/null || true
    chown -R hcb:hcb /var/lib/hcb/dist
fi
chown root:hcb /etc/hcb/server.env
chmod 640 /etc/hcb/server.env
if command -v systemctl >/dev/null 2>&1; then
    systemctl daemon-reload || true
    systemctl enable hcb-server.service >/dev/null 2>&1 || true
    # Updates requested in the web console are installed by a root helper.
    systemctl enable --now hcb-update.path >/dev/null 2>&1 || true
    # An upgrade by hand (dpkg -i, rpm -U) runs the new version right away.
    systemctl try-restart hcb-server.service >/dev/null 2>&1 || true
fi
# The Huawei Cloud Backup appliance (not other servers): the setup menu on its screen
# and hardened SSH, kernel and PostgreSQL settings.
if [ -f /var/lib/hcb/.appliance-ready ] || [ -x /usr/local/sbin/hcb-firstboot ]; then
    a=/usr/share/hcb/appliance
    install -m 0644 $a/hcb-menu.sh /etc/profile.d/hcb-menu.sh
    install -m 0440 $a/sudoers-hcb-setup /etc/sudoers.d/hcb-setup
    install -m 0644 $a/sysctl-hcb.conf /etc/sysctl.d/90-hcb-console.conf
    install -m 0644 $a/modprobe-hcb.conf /etc/modprobe.d/60-hcb.conf
    # PostgreSQL settings are not for everyone to read (Lynis DBS-1828).
    chmod o-rwx /etc/postgresql/*/main/*.conf 2>/dev/null || true
    sysctl -q -p /etc/sysctl.d/90-hcb-console.conf 2>/dev/null || true
    # At every start: grow the root file system to an enlarged disk, and
    # write the login screen (it shows the initial password only until
    # admin's password is changed).
    install -m 0755 $a/hcb-appliance-boot /usr/local/sbin/hcb-appliance-boot
    install -m 0644 $a/hcb-appliance-boot.service /etc/systemd/system/hcb-appliance-boot.service
    install -m 0644 $a/hcb-dns.path /etc/systemd/system/hcb-dns.path
    install -m 0644 $a/hcb-dns.service /etc/systemd/system/hcb-dns.service
    # No ICMP timestamp answers (with nftables, part of new images).
    install -m 0644 $a/hcb-icmp.service /etc/systemd/system/hcb-icmp.service
    systemctl daemon-reload 2>/dev/null || true
    systemctl enable hcb-icmp.service >/dev/null 2>&1 || true
    systemctl restart hcb-icmp.service >/dev/null 2>&1 || true
    systemctl enable hcb-appliance-boot.service >/dev/null 2>&1 || true
    systemctl enable --now hcb-dns.path >/dev/null 2>&1 || true
    /usr/local/sbin/hcb-appliance-boot dns >/dev/null 2>&1 || true
    if [ -f /var/lib/hcb/.appliance-ready ]; then
        /usr/local/sbin/hcb-appliance-boot >/dev/null 2>&1 || true
    fi
    if [ -d /etc/ssh/sshd_config.d ]; then
        install -m 0644 $a/sshd-hcb.conf /etc/ssh/sshd_config.d/50-hcb.conf
        # Inside the installer (no host keys yet) sshd -t fails anyway: take
        # the file out only when it is what makes the check fail.
        if sshd -t 2>/dev/null; then
            systemctl reload ssh 2>/dev/null || systemctl reload sshd 2>/dev/null || true
        else
            mv /etc/ssh/sshd_config.d/50-hcb.conf /etc/ssh/50-hcb.conf.off
            if sshd -t 2>/dev/null; then
                rm -f /etc/ssh/50-hcb.conf.off
            else
                mv /etc/ssh/50-hcb.conf.off /etc/ssh/sshd_config.d/50-hcb.conf
            fi
        fi
    fi
fi
echo "Huawei Cloud Backup server installed."
echo "1. Create a PostgreSQL database and user, then set HCB_DB in /etc/hcb/server.env"
echo "2. systemctl start hcb-server"
echo "3. Open https://<this-host>:8443 (admin password: /var/lib/hcb/initial-admin-password.txt)"
