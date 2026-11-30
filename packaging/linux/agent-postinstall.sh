#!/bin/sh
set -e
mkdir -p /etc/hcb
chmod 700 /etc/hcb
if command -v systemctl >/dev/null 2>&1; then
    systemctl daemon-reload || true
    systemctl enable hcb-agent.service >/dev/null 2>&1 || true
    systemctl restart hcb-agent.service || true
fi
if [ ! -f /etc/hcb/agent.json ]; then
    echo "Huawei Cloud Backup agent installed. Enroll it with:"
    echo "  hcb-agent enroll --server https://<server>:8443 --token <token> --fingerprint SHA256:<...>"
fi
