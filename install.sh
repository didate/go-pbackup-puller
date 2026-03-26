#!/bin/bash
set -e

BINARY_DIR="$HOME/bin"
BINARY_PATH="$BINARY_DIR/go-backup"
CONFIG_DIR="$HOME/.config/go-backup"
CONFIG_PATH="$CONFIG_DIR/config.yaml"
PLIST_NAME="com.go-backup.plist"
PLIST_PATH="$HOME/Library/LaunchAgents/$PLIST_NAME"
LOG_PATH="$HOME/backups/go-backup.log"
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"

echo "Building go-backup..."
mkdir -p "$BINARY_DIR"
cd "$SCRIPT_DIR"
go build -o "$BINARY_PATH" .
echo "Binary installed at $BINARY_PATH"

if [ ! -f "$CONFIG_PATH" ]; then
    echo "Creating config directory and example config..."
    mkdir -p "$CONFIG_DIR"
    cp "$SCRIPT_DIR/config.example.yaml" "$CONFIG_PATH"
    echo "Config created at $CONFIG_PATH — edit it with your server details"
else
    echo "Config already exists at $CONFIG_PATH"
fi

echo "Creating launchd plist..."
cat > "$PLIST_PATH" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.go-backup</string>
    <key>ProgramArguments</key>
    <array>
        <string>$BINARY_PATH</string>
    </array>
    <key>RunAtLoad</key>
    <true/>
    <key>StartInterval</key>
    <integer>86400</integer>
    <key>StandardOutPath</key>
    <string>$LOG_PATH</string>
    <key>StandardErrorPath</key>
    <string>$LOG_PATH</string>
</dict>
</plist>
EOF

echo "Plist created at $PLIST_PATH"

# Unload if already loaded, ignore errors
launchctl unload "$PLIST_PATH" 2>/dev/null || true

echo "Loading launchd agent..."
launchctl load "$PLIST_PATH"

echo ""
echo "Done! go-backup is installed and will run at login and every 24 hours."
echo "Verify with: launchctl list | grep go-backup"
echo "Run manually: $BINARY_PATH"
