#!/usr/bin/env bash
# Removes bunboard: the service, binary, config, token, and system user.
set -euo pipefail

INSTALL_PATH="/usr/local/bin/bunboard"
CONFIG_DIR="/etc/bunboard"
DEFAULTS_FILE="/etc/default/bunboard"
SERVICE_FILE="/etc/systemd/system/bunboard.service"
SERVICE_USER="bunboard"

if [ "$(id -u)" -ne 0 ]; then
    echo "error: must be run as root (use sudo)" >&2
    exit 1
fi

if systemctl is-active --quiet bunboard 2>/dev/null; then
    echo "Stopping bunboard..."
    systemctl stop bunboard
fi

if systemctl is-enabled --quiet bunboard 2>/dev/null; then
    systemctl disable bunboard
fi

if [ -f "$SERVICE_FILE" ]; then
    rm "$SERVICE_FILE"
    systemctl daemon-reload
fi

for path in "$INSTALL_PATH" "$DEFAULTS_FILE"; do
    if [ -f "$path" ]; then
        rm "$path"
        echo "Removed $path"
    fi
done

if [ -d "$CONFIG_DIR" ]; then
    rm -rf "$CONFIG_DIR"
    echo "Removed $CONFIG_DIR"
fi

if id -u "$SERVICE_USER" &>/dev/null; then
    userdel "$SERVICE_USER"
    echo "Removed user $SERVICE_USER"
fi

echo ""
echo "bunboard has been uninstalled."
