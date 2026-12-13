#!/usr/bin/env bash
# Installs or upgrades bunboard as a systemd service.
#
# From a GitHub release:
#   curl -fsSL https://raw.githubusercontent.com/agiannif/bunboard/main/deployments/native/install.sh | sudo bash
#
# From local files (what `make deploy` does):
#   sudo BINARY=/tmp/bunboard CONFIG_EXAMPLE=/tmp/config.example.toml \
#       SERVICE_TEMPLATE=/tmp/bunboard.service bash install.sh
#
# Upgrades never overwrite an existing token or config file.
set -euo pipefail

GITHUB_REPO="agiannif/bunboard"
INSTALL_PATH="/usr/local/bin/bunboard"
CONFIG_DIR="/etc/bunboard"
CONFIG_FILE="$CONFIG_DIR/config.toml"
DEFAULTS_FILE="/etc/default/bunboard"
SERVICE_FILE="/etc/systemd/system/bunboard.service"
SERVICE_USER="bunboard"

# ---- prereqs ----------------------------------------------------------------

if [ "$(id -u)" -ne 0 ]; then
    echo "error: must be run as root (use sudo)" >&2
    exit 1
fi

for cmd in curl systemctl; do
    if ! command -v "$cmd" &>/dev/null; then
        echo "error: required command not found: $cmd" >&2
        exit 1
    fi
done

# ---- release download (skipped when local files are given) ------------------

release_url() {
    echo "https://github.com/$GITHUB_REPO/releases/download/$VERSION/$1"
}

if [ -z "${BINARY:-}" ] || [ -z "${CONFIG_EXAMPLE:-}" ] || [ -z "${SERVICE_TEMPLATE:-}" ]; then
    case "$(uname -m)" in
        x86_64)  ARCH="linux-amd64" ;;
        aarch64) ARCH="linux-arm64" ;;
        armv7l)  ARCH="linux-armhf" ;;
        *)
            echo "error: unsupported architecture: $(uname -m)" >&2
            exit 1
            ;;
    esac

    if [ -z "${VERSION:-}" ]; then
        echo "Fetching latest release version..."
        VERSION=$(curl -fsSL "https://api.github.com/repos/$GITHUB_REPO/releases/latest" \
            | grep '"tag_name"' \
            | sed 's/.*"tag_name": *"\([^"]*\)".*/\1/')
    fi
    if [ -z "$VERSION" ]; then
        echo "error: could not determine version — set VERSION=vX.Y.Z to pin one" >&2
        exit 1
    fi

    DOWNLOAD_DIR=$(mktemp -d)
    trap 'rm -rf "$DOWNLOAD_DIR"' EXIT
    echo "Downloading bunboard $VERSION ($ARCH)..."
    if [ -z "${BINARY:-}" ]; then
        BINARY="$DOWNLOAD_DIR/bunboard"
        curl -fsSL "$(release_url "bunboard-$ARCH")" -o "$BINARY"
    fi
    if [ -z "${CONFIG_EXAMPLE:-}" ]; then
        CONFIG_EXAMPLE="$DOWNLOAD_DIR/config.example.toml"
        curl -fsSL "$(release_url config.example.toml)" -o "$CONFIG_EXAMPLE"
    fi
    if [ -z "${SERVICE_TEMPLATE:-}" ]; then
        SERVICE_TEMPLATE="$DOWNLOAD_DIR/bunboard.service"
        curl -fsSL "$(release_url bunboard.service)" -o "$SERVICE_TEMPLATE"
    fi
fi

for f in "$BINARY" "$CONFIG_EXAMPLE" "$SERVICE_TEMPLATE"; do
    if [ ! -f "$f" ]; then
        echo "error: file not found: $f" >&2
        exit 1
    fi
done

# ---- stop existing service (upgrade path) -----------------------------------

if systemctl is-active --quiet bunboard 2>/dev/null; then
    echo "Stopping bunboard for upgrade..."
    systemctl stop bunboard
fi

# ---- binary -----------------------------------------------------------------

install -m 0755 "$BINARY" "$INSTALL_PATH"

# ---- system user ------------------------------------------------------------

if ! id -u "$SERVICE_USER" &>/dev/null; then
    useradd --system --no-create-home --shell /usr/sbin/nologin "$SERVICE_USER"
fi

# ---- config (first install only) --------------------------------------------

mkdir -p "$CONFIG_DIR"
if [ ! -f "$CONFIG_FILE" ]; then
    install -m 0644 "$CONFIG_EXAMPLE" "$CONFIG_FILE"
    echo "Wrote example config to $CONFIG_FILE"
fi

if [ ! -f "$DEFAULTS_FILE" ]; then
    cat > "$DEFAULTS_FILE" << EOF
BUNBOARD_TOKEN=REPLACE_ME
BUNBOARD_CONFIG=$CONFIG_FILE
EOF
    echo "Wrote $DEFAULTS_FILE"
fi
# The token is a secret: readable by root and the service only.
chown "root:$SERVICE_USER" "$DEFAULTS_FILE"
chmod 0640 "$DEFAULTS_FILE"

# ---- systemd unit -----------------------------------------------------------

install -m 0644 "$SERVICE_TEMPLATE" "$SERVICE_FILE"
systemctl daemon-reload
systemctl enable bunboard

# ---- start, or explain what's missing ---------------------------------------

echo ""
if grep -q '^BUNBOARD_TOKEN=REPLACE_ME$' "$DEFAULTS_FILE"; then
    echo "bunboard is installed but not started. Next steps:"
    echo ""
    echo "  1. Put your Vestaboard Cloud API token (Read + Write) in $DEFAULTS_FILE"
    echo "  2. Set your location, timezone, and chores in $CONFIG_FILE"
    echo "  3. sudo systemctl restart bunboard"
elif ! config_error=$(runuser -u "$SERVICE_USER" -- env BUNBOARD_CONFIG="$CONFIG_FILE" "$INSTALL_PATH" preview 2>&1 >/dev/null); then
    # Starting with a bad config would just restart-loop, so stop here.
    echo "bunboard is installed but not started: the config has a problem."
    echo ""
    echo "  $config_error"
    echo ""
    echo "Fix $CONFIG_FILE, then: sudo systemctl restart bunboard"
    exit 1
else
    systemctl restart bunboard
    echo "bunboard installed and running."
fi
echo ""
echo "  Status:   sudo systemctl status bunboard"
echo "  Logs:     sudo journalctl -u bunboard -f"
echo "  Preview:  sudo -u bunboard BUNBOARD_CONFIG=$CONFIG_FILE bunboard preview"
