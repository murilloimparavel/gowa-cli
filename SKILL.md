---
name: gowa-cli
description: "WhatsApp CLI for AI agents — send messages, search chats, manage groups, and read contacts with structured JSON output, semantic exit codes, and built-in safety (rate limiting, circuit breaker, audit log). Use when you need to interact with WhatsApp programmatically. Requires a paired WhatsApp session and the gowa daemon running."
---

# GOWA CLI — WhatsApp for AI Agents

Single-binary WhatsApp CLI with daemon architecture, structured JSON output, and multi-layer safety.

## Quick start

```bash
# Install (macOS/Linux)
brew install murilloimparavel/tap/gowa

# Or download binary
curl -fsSL https://github.com/murilloimparavel/gowa-cli/releases/latest/download/gowa_$(uname -s)_$(uname -m).tar.gz | tar xz -C /usr/local/bin/

# Or build from source
go install github.com/murilloimparavel/gowa-cli@latest
```

## Setup (one-time, interactive — requires human)

```bash
gowa pair          # scan QR code with WhatsApp on phone
gowa daemon start  # start background daemon
```

## Sending messages

```bash
# Text message
gowa send text --to 5511999999999 "Hello from agent" --json --accept-risk

# Image with caption
gowa send image --to 5511999999999 ./chart.png --caption "Q4 results" --json --accept-risk

# File attachment
gowa send file --to 5511999999999 ./report.pdf --json --accept-risk

# Validate without sending (no side effects, no rate limit consumption)
gowa send text --to 5511999999999 "test" --dry-run --json
```

## Reading data

```bash
# Get full system state (daemon, config, rates, unread chats)
gowa context --json

# List chats with unread counts
gowa chat list --json
...
# Search messages (FTS5 full-text search)
gowa chat search "invoice" --json

# Get messages from a specific chat
gowa chat messages 5511999999999@s.whatsapp.net --json --limit 20

# List contacts
gowa contact list --json

# Search contacts
gowa contact search "Alice" --json
```

## Groups

```bash
# List groups
gowa group list --json

# Group details
gowa group info 120363012345678901@g.us --json

# Create group
gowa group create "Project Alpha" 5511999999999 5511888888888 --json --accept-risk

# Community sub-groups
gowa group subgroups 120363012345678901@g.us --json
```

## Daemon management

```bash
gowa daemon start          # start in background
gowa daemon status --json  # check connection state
gowa daemon stop           # graceful shutdown
gowa daemon logs           # view daemon logs
```

## Device & session

```bash
gowa device --json    # show paired device info
gowa version --json   # show CLI version
gowa logout           # disconnect and clean up session
```

## Output modes

| Flag | Behavior | Use case |
|------|----------|----------|
| `--json` | Structured JSON on stdout | Agent parsing |
| `--quiet` | Bare values, one per line | Shell scripts |
| _(piped)_ | Auto-JSON when stdout is not a TTY | Pipeline composition |
| `--fields` | Select specific output fields | Reduce payload |

## Exit codes

| Code | Meaning | Recommended action |
|------|---------|-------------------|
| 0 | Success | Parse output, proceed |
| 1 | General error / daemon not running | Check daemon, retry |
| 2 | Bad input / usage error | Fix command, don't retry |
| 3 | Not found (group/contact) | Handle missing resource |
| 4 | Permission error (not admin) | Skip or escalate |
| 5 | Connection / WhatsApp error | Retry with backoff |
| 6 | Rate limited | Wait, then retry |
| 7 | Session expired | Prompt user to run `gowa pair` |

## Safety constraints (always active)

- **Rate limits:** 3 msg/min, 30/hr, 200/day (atomic, fail-safe)
- **Group limits:** 5 create/join per hour, 20/day
- **Circuit breaker:** 5 failures in 30min → 30min cooldown
- **Risk gate:** `--accept-risk` required for sends (or `GOWA_RISK_ACCEPTED=true`)
- **Audit log:** Every send logged in `~/.config/gowa/audit.log` (JSONL)
- **Dry-run:** `--dry-run` validates without side effects

## Machine-readable manifest

Full command schema available at [`gowa.tools.json`](https://github.com/murilloimparavel/gowa-cli/blob/main/gowa.tools.json) (31 KB) — every command, flag, output field, exit code, and safety constraint in JSON.

## Environment variables

| Variable | Default | Description |
|----------|---------|-------------|
| `GOWA_RISK_ACCEPTED` | `false` | Skip risk warning for sends |
| `GOWA_OUTPUT` | `table` | Default output format |
| `GOWA_TIMEOUT` | `30s` | Request timeout |
| `GOWA_DEVICE_ID` | _(auto)_ | Override device JID |

## Files

| Path | Purpose |
|------|---------|
| `~/.config/gowa/config.yaml` | Configuration |
| `~/.config/gowa/session.db` | WhatsApp session (SQLite) |
| `~/.config/gowa/messages.db` | Message store with FTS5 |
| `~/.config/gowa/state.json` | Rate limit state |
| `~/.config/gowa/audit.log` | Send audit trail (JSONL) |
