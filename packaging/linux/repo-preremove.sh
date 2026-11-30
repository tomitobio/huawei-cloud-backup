#!/bin/sh
set -e
if command -v systemctl >/dev/null 2>&1; then
    systemctl stop hcb-repo.service >/dev/null 2>&1 || true
    systemctl disable hcb-repo.service >/dev/null 2>&1 || true
fi
