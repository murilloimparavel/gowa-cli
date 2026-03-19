# Skill: GOWA CLI Usage

This skill teaches AI agents how to USE the gowa CLI to send WhatsApp messages and manage devices. This is for consumers of the CLI, not developers.

## Prerequisites

1. GOWA server running (default: http://localhost:3000)
2. `gowa` binary in PATH
3. Authenticated: `gowa auth login --url http://localhost:3000 --username admin --password secret`
4. Risk accepted (first send only): add `--accept-risk` flag or set `risk_accepted: true` in config

## Command Reference

### Authentication

```bash
# Login (interactive if in TTY, flags for scripts)
gowa auth login --url http://localhost:3000 --username admin --password secret

# Check auth status
gowa auth status
gowa auth status --json

# Logout
gowa auth logout
```

### Device Management

```bash
# List all devices
gowa device list
gowa device list --json

# Set default device (use JID from device list)
gowa device use 628xxx@s.whatsapp.net

# Check device connection status
gowa device status
gowa device status 628xxx@s.whatsapp.net

# Login device via QR code
gowa device login 628xxx
```

### Sending Messages

All send commands require `--accept-risk` on first use.

```bash
# Send text message
gowa send text --to 5511999999999 "Hello from CLI"

# Send with reply
gowa send text --to 5511999999999 "Reply to this" --reply MSG_ID

# Pipe message from stdin
echo "Hello from pipe" | gowa send text --to 5511999999999

# Send image
gowa send image --to 5511999999999 --file photo.jpg
gowa send image --to 5511999999999 --file photo.jpg --caption "Check this out"

# Send file/document
gowa send file --to 5511999999999 --file report.pdf
```

### Dry Run (Preview Without Sending)

```bash
# Preview what would be sent without actually sending
gowa send text --to 5511999999999 "Hello" --dry-run
gowa send image --to 5511999999999 --file photo.jpg --dry-run

# Combine with --json to inspect the request payload
gowa send text --to 5511999999999 "Hello" --dry-run --json
```

### Batch Sending with --to-file

```bash
# Send same message to all phones listed in a file (one per line, 2s delay)
gowa send text --to-file contacts.txt "Hello from batch"

# Combine with --dry-run to validate the file first
gowa send text --to-file contacts.txt "Hello" --dry-run

# contacts.txt format (one phone per line, E.164):
# 5511999999991
# 5511999999992
# 5511999999993
```

### Timeout for Slow Connections

```bash
# Increase timeout for slow or remote servers
gowa send text --to 5511999999999 "Hello" --timeout 60s

# Or via environment variable
export GOWA_TIMEOUT=60s
gowa send text --to 5511999999999 "Hello"
```

### Chat History

```bash
# List recent chats
gowa chat list
gowa chat list --limit 20 --search "john"

# Get messages from a chat
gowa chat messages 5511999999999
gowa chat messages 5511999999999 --limit 50
gowa chat messages 5511999999999 --since 2024-01-15T00:00:00Z --until 2024-01-16T00:00:00Z
gowa chat messages GROUP_JID --search "keyword"
```

### Raw API Access (Escape Hatch)

```bash
# GET request
gowa api GET /devices
gowa api GET /chats --query limit=10

# POST with fields
gowa api POST /send/message --field phone=5511999999999 --field message="Hello"

# POST with JSON body from file
cat body.json | gowa api POST /send/message --input -
gowa api POST /send/message --input body.json

# DELETE
gowa api DELETE /devices/123
```

### Version and Completion

```bash
gowa version
gowa version --json

# Shell completions
source <(gowa completion bash)
gowa completion zsh > "${fpath[1]}/_gowa"
gowa completion fish | source
```

## Output Modes

All commands support three output modes:

| Flag | Mode | Use Case |
|------|------|----------|
| (none) | table | Human-readable, colored tables |
| --json | JSON | Machine-parseable, full data |
| --quiet | quiet | Bare primary value (ID, status) for scripting |

### JSON Output Parsing with jq

```bash
# Get device IDs as list
gowa device list --json | jq -r '.[].id'

# Get message ID after sending
MSG_ID=$(gowa send text --to 5511999999999 "Hello" --json | jq -r '.message_id')

# Check if authenticated
gowa auth status --json | jq -r '.authenticated'

# Get unread chat count
gowa chat list --json | jq '[.[] | select(.unread_count > 0)] | length'
```

### Quiet Mode for Scripting

```bash
# Get just the message ID
MSG_ID=$(gowa send text --to 5511999999999 "Hello" --quiet)

# Get device status as bare value
gowa device status --quiet
```

## Exit Codes

Always check exit codes in scripts:

| Code | Meaning | Action |
|------|---------|--------|
| 0 | Success | Continue |
| 1 | General error | Check stderr for details |
| 2 | Bad input / usage error | Fix flags or arguments |
| 3 | Auth error | Run `gowa auth login` |
| 4 | Not found | Check resource ID |
| 5 | Server error | Check if GOWA server is running |
| 6 | Rate limited | Wait and retry (see below) |

### JSON Error Parsing from stderr

When `--json` is active, errors are emitted as structured JSON on stderr:

```bash
# Capture structured error from stderr
ERROR=$(gowa send text --to "bad-phone" "Hello" --json 2>&1 1>/dev/null)
echo "$ERROR" | jq '.type'       # e.g. "usage_error"
echo "$ERROR" | jq '.recovery'   # e.g. "Use E.164 format: 5511999999999"

# In scripts, capture both stdout and stderr separately
RESULT=$(gowa send text --to "$PHONE" "$MSG" --json 2>/tmp/gowa-err.json)
if [ $? -ne 0 ]; then
  ERROR_TYPE=$(jq -r '.type' /tmp/gowa-err.json)
  RECOVERY=$(jq -r '.recovery' /tmp/gowa-err.json)
  echo "Error ($ERROR_TYPE): $RECOVERY"
fi
```

### Error Handling in Scripts

```bash
gowa send text --to "$PHONE" "$MESSAGE"
EXIT_CODE=$?

case $EXIT_CODE in
  0) echo "Sent successfully" ;;
  3) echo "Auth expired, re-login needed" && gowa auth login ... ;;
  5) echo "Server down, retrying in 30s" && sleep 30 && gowa send text --to "$PHONE" "$MESSAGE" ;;
  6) echo "Rate limited, waiting..." && sleep 60 && gowa send text --to "$PHONE" "$MESSAGE" ;;
  *) echo "Failed with exit code $EXIT_CODE" ;;
esac
```

## Rate Limit Handling

GOWA CLI enforces local rate limits to protect WhatsApp accounts from bans:
- **3 messages per minute**
- **30 messages per hour**
- **200 messages per day**

The server may also return HTTP 429 (exit code 6).

### Rate-Limit-Aware Batch Sending

```bash
#!/bin/bash
# Send to a list of contacts with rate limit awareness
CONTACTS=("5511999999991" "5511999999992" "5511999999993")
MESSAGE="Hello from batch"

for PHONE in "${CONTACTS[@]}"; do
  gowa send text --to "$PHONE" "$MESSAGE"
  EXIT_CODE=$?

  if [ $EXIT_CODE -eq 6 ]; then
    echo "Rate limited. Waiting 60 seconds..."
    sleep 60
    gowa send text --to "$PHONE" "$MESSAGE"  # retry
  elif [ $EXIT_CODE -ne 0 ]; then
    echo "Failed to send to $PHONE (exit $EXIT_CODE)"
  fi

  # Respect rate limits: wait between sends
  sleep 21  # 3/min = 1 every 20s, add 1s buffer
done
```

### Batch Sending with JSON Output Logging

```bash
#!/bin/bash
LOG_FILE="send-results.jsonl"

while IFS=, read -r phone message; do
  RESULT=$(gowa send text --to "$phone" "$message" --json 2>/dev/null)
  EXIT_CODE=$?
  echo "{\"phone\":\"$phone\",\"exit_code\":$EXIT_CODE,\"result\":$RESULT}" >> "$LOG_FILE"
  sleep 21
done < contacts.csv
```

### Batch Sending with --to-file (Recommended)

```bash
# Simpler alternative using built-in --to-file (handles delay automatically)
gowa send text --to-file contacts.txt "Hello from batch" --json > results.jsonl 2> errors.jsonl
```

## Pipe Patterns

```bash
# Generate message and pipe
date | gowa send text --to 5511999999999

# Multi-line message
cat <<'EOF' | gowa send text --to 5511999999999
Hello,
This is a multi-line message
sent from the CLI.
EOF

# Command output as message
df -h | gowa send text --to 5511999999999

# Forward a notification
echo "Build #${BUILD_ID} completed" | gowa send text --to 5511999999999
```

## Integration Examples

### CI/CD Notification

```bash
# In GitHub Actions / Jenkins / etc.
# Use GOWA_RISK_ACCEPTED to skip interactive risk prompt in CI
export GOWA_RISK_ACCEPTED=true
gowa send text --to "$NOTIFY_PHONE" \
  "Deploy completed: $APP_NAME v$VERSION to $ENVIRONMENT"
```

### Cron Job Alert

```bash
# crontab entry
0 9 * * * /usr/local/bin/gowa send text --to 5511999999999 "Good morning! Daily report ready."
```

### Monitoring Alert

```bash
if ! curl -sf http://myapp.com/health > /dev/null; then
  gowa send text --to "$ONCALL_PHONE" \
    "ALERT: myapp.com health check failed at $(date -u +%Y-%m-%dT%H:%M:%SZ)"
fi
```

### Chat Export

```bash
# Export chat to JSON file
gowa chat messages 5511999999999 --limit 1000 --json > chat-export.json

# Search across chats
gowa chat list --json | jq -r '.[].jid' | while read jid; do
  echo "=== $jid ==="
  gowa chat messages "$jid" --limit 5 --search "keyword" --json
done
```

## Global Flags (available on all commands)

| Flag | Description |
|------|-------------|
| --json | Output in JSON format |
| --quiet | Minimal output (bare values) |
| --device | Override default device JID |
| --api-url | Override GOWA server URL |
| --no-color | Disable colored output |
| --accept-risk | Acknowledge unofficial API risks |
| --timeout | HTTP request timeout (default 30s) |
| --dry-run | Preview send commands without sending |
| --to-file | Batch send to phones listed in a file |

## Environment Variables

All config values can be set via environment with `GOWA_` prefix:

```bash
export GOWA_API_URL=http://gowa-server:3000
export GOWA_USERNAME=admin
export GOWA_PASSWORD=secret
export GOWA_DEVICE_ID=628xxx@s.whatsapp.net
export GOWA_RISK_ACCEPTED=true    # Skip risk prompt (for CI/CD)
export GOWA_TIMEOUT=60s           # Custom HTTP timeout
```
