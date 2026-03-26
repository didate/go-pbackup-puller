# go-backup

Automated PostgreSQL backup puller. Connects to a remote server via SSH/SFTP, downloads the latest daily backup, and keeps only the last N backups locally.

## Prerequisites

- Go 1.21+
- SSH access to the remote server with key-based authentication (no passphrase)
- Remote server with daily PostgreSQL backups in a directory (e.g. `/var/pgbackups/`), where each backup is a folder named like `backup20260325_223001-daily`

## Configuration

Create the config file at `~/.config/go-backup/config.yaml`:

```yaml
host: "server.example.com"
port: 22
user: "username"
key_path: "~/.ssh/id_rsa"
remote_path: "/var/pgbackups"
local_path: "~/backups"
keep: 7
interval: 7
# Optional: only download specific files. If omitted, all files are downloaded.
files:
  - "mydb.sql.gz"
  - "otherdb.sql.gz"
```

| Field         | Description                              | Default          |
|---------------|------------------------------------------|------------------|
| `host`        | Remote server hostname or IP             | *(required)*     |
| `port`        | SSH port                                 | `22`             |
| `user`        | SSH username                             | *(required)*     |
| `key_path`    | Path to SSH private key                  | `~/.ssh/id_rsa`  |
| `remote_path` | Remote directory containing backups      | *(required)*     |
| `local_path`  | Local directory to store backups         | *(required)*     |
| `keep`        | Number of backups to retain locally      | `7`              |
| `interval`    | Days between pulls (checked daily)       | `7`              |
| `files`       | List of specific files to download       | all files        |

## Installation

### macOS — Automatic (install.sh)

The install script builds the binary, creates the config, and sets up a launchd agent to run at login.

```bash
git clone <repo-url> && cd go-backup
bash install.sh
```

This will:
1. Build the binary to `~/bin/go-backup`
2. Copy `config.example.yaml` to `~/.config/go-backup/config.yaml` (if it doesn't exist)
3. Create and load a launchd plist (`~/Library/LaunchAgents/com.go-backup.plist`) that runs at login and every 24 hours

After install, edit the config with your server details:

```bash
nano ~/.config/go-backup/config.yaml
```

Verify the agent is loaded:

```bash
launchctl list | grep go-backup
```

To uninstall:

```bash
launchctl unload ~/Library/LaunchAgents/com.go-backup.plist
rm ~/Library/LaunchAgents/com.go-backup.plist
rm ~/bin/go-backup
```

### macOS — Manual

```bash
go build -o go-backup .
mkdir -p ~/.config/go-backup
cp config.example.yaml ~/.config/go-backup/config.yaml
# Edit config with your server details
nano ~/.config/go-backup/config.yaml
# Run manually
./go-backup
```

To run at login without `install.sh`, create `~/Library/LaunchAgents/com.go-backup.plist`:

```xml
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN"
  "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.go-backup</string>
    <key>ProgramArguments</key>
    <array>
        <string>/Users/YOURUSER/bin/go-backup</string>
    </array>
    <key>RunAtLoad</key>
    <true/>
    <key>StartInterval</key>
    <integer>86400</integer>
    <key>StandardOutPath</key>
    <string>/Users/YOURUSER/backups/go-backup.log</string>
    <key>StandardErrorPath</key>
    <string>/Users/YOURUSER/backups/go-backup.log</string>
</dict>
</plist>
```

Then load it:

```bash
launchctl load ~/Library/LaunchAgents/com.go-backup.plist
```

### Windows

```powershell
go build -o go-backup.exe .
mkdir "$env:USERPROFILE\.config\go-backup"
copy config.example.yaml "$env:USERPROFILE\.config\go-backup\config.yaml"
# Edit config with your server details
notepad "$env:USERPROFILE\.config\go-backup\config.yaml"
# Run manually
.\go-backup.exe
```

To run at login, create a scheduled task:

```powershell
$action = New-ScheduledTaskAction -Execute "$env:USERPROFILE\bin\go-backup.exe"
$trigger = New-ScheduledTaskTrigger -Daily -At "08:00"
Register-ScheduledTask -TaskName "go-backup" -Action $action -Trigger $trigger -Description "Pull latest PostgreSQL backup"
```

To uninstall:

```powershell
Unregister-ScheduledTask -TaskName "go-backup" -Confirm:$false
Remove-Item "$env:USERPROFILE\bin\go-backup.exe"
```

## Usage

Run manually at any time:

```bash
./go-backup
```

The program will:
1. Check if the last pull was more than `interval` days ago — skip if not
2. Connect to the remote server via SSH
3. Find the latest `backup*-daily` directory
4. Download files (all or only those listed in `files`) if not already present locally
5. Remove old backups, keeping only the configured number

The pull state is stored in `<local_path>/.last-pull`. Delete this file to force a new pull.

Logs are written to `<local_path>/go-backup.log`:

```
2026-03-26 10:00:00 [INFO] Starting go-backup
2026-03-26 10:00:01 [INFO] Connecting to user@server.example.com:22
2026-03-26 10:00:02 [INFO] Latest backup: backup20260325_223001-daily
2026-03-26 10:00:02 [INFO] Downloading mydb.sql.gz (1234567 bytes)
2026-03-26 10:00:05 [INFO] Download complete
2026-03-26 10:00:05 [INFO] Purging old backup: backup20260318_223001-daily
2026-03-26 10:00:05 [INFO] go-backup finished
```
