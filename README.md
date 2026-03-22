# GOWA CLI

[![Go Version](https://img.shields.io/badge/Go-1.24+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

**WhatsApp CLI for AI agents and developers.**

---

## What is GOWA CLI?

GOWA CLI (`gowa`) is a Go command-line tool for WhatsApp built on [whatsmeow](https://github.com/tulir/whatsmeow). It compiles to a **single binary with zero external dependencies** — no Docker, no servers, no runtime requirements.

- **Embedded WhatsApp connection** via whatsmeow (multi-device API)
- **Daemon mode** keeps WhatsApp connected in the background
- **Agent-friendly** — JSON output, semantic exit codes, structured errors on stderr
- **Safety-first** — rate limiter, audit log, risk acknowledgment gate, dry-run mode
- **Scriptable** — pipe messages via stdin, chain commands in shell scripts, use `--quiet` for subshells

## Quick Start

```bash
# Install
go install github.com/murilloimparavel/gowa-cli@latest

# Pair your WhatsApp account (interactive terminal required)
gowa pair

# Start the background daemon
gowa daemon start

# Send a message
gowa send text --to 5511999999999 "Hello from GOWA!" --accept-risk

# Check daemon status
gowa daemon status

# Disconnect and clean up
gowa logout
```

## Commands Reference

| Command | Description |
|---------|-------------|
| `gowa pair [--phone NUMBER] [--qr-file PATH] [--force]` | Link WhatsApp account via QR code or phone number |
| `gowa daemon start` | Start background daemon (keeps WhatsApp connected) |
| `gowa daemon stop` | Stop the background daemon |
| `gowa daemon status` | Show daemon running state and connection info |
| `gowa daemon logs` | Tail daemon log output |
| `gowa send text --to PHONE "message" --accept-risk` | Send a text message |
| `gowa send image --to PHONE --file photo.jpg --accept-risk` | Send an image |
| `gowa send file --to PHONE --file doc.pdf --accept-risk` | Send a file |
| `gowa chat list` | List recent conversations |
| `gowa chat messages --jid JID` | Retrieve message history |
| `gowa device status` | Show current device info |
| `gowa device use --jid JID` | Switch active device |
| `gowa logout [--purge]` | Unlink WhatsApp, stop daemon, clean up session |
| `gowa version` | Print version, commit, and build date |
| `gowa completion bash\|zsh\|fish\|powershell` | Generate shell completion scripts |

### Global Flags

| Flag | Description |
|------|-------------|
| `--json` | Output in JSON format |
| `--quiet` | Minimal output (bare values for scripting) |
| `--device JID` | Override default device JID |
| `--no-color` | Disable colored output |
| `--accept-risk` | Acknowledge use of unofficial WhatsApp API |
| `--timeout DURATION` | Request timeout (default: `30s`) |

### Send-Specific Flags

| Flag | Description |
|------|-------------|
| `--to PHONE` | Recipient phone number (E.164 format, no `+`) |
| `--to-file PATH` | File with one phone number per line |
| `--dry-run` | Validate inputs without actually sending |

## Architecture

```
gowa pair         --> links WhatsApp account (one-time, interactive)
gowa daemon start --> background process keeps WhatsApp connected
gowa send/chat/*  --> commands talk to daemon via Unix socket (JSON-RPC)
gowa logout       --> unlinks WhatsApp, stops daemon, removes session
```

The daemon is a long-running process that holds the WhatsApp WebSocket connection open. All other commands are short-lived clients that communicate with the daemon through a Unix domain socket using JSON-RPC. This means pairing happens once, and subsequent commands execute instantly without reconnecting.

## Agent Integration

GOWA CLI is designed for AI agents (Claude Code, Cursor, Codex, etc.):

1. **Human pairs once** in an interactive terminal: `gowa pair`
2. **Agent starts daemon**: `gowa daemon start`
3. **Agent sends messages**: `gowa send text --to 5511999999999 "msg" --json --accept-risk`
4. **Agent reads chats**: `gowa chat list --json`

### Why it works well for agents

- **`--json` flag** on every command produces machine-readable output on stdout
- **Structured errors** are written as JSON to stderr when `--json` is active
- **Semantic exit codes** (0-7) let agents branch on error type without parsing text
- **`--quiet` mode** outputs bare values for easy `$(gowa ...)` subshell usage
- **`--dry-run`** lets agents validate commands without side effects

## Safety

GOWA CLI includes multiple safety layers to protect your WhatsApp account from bans:

| Protection | Details |
|-----------|---------|
| **Rate limiter** | 3 messages/minute, 30/hour, 200/day |
| **Risk gate** | `--accept-risk` flag required for all send operations |
| **Dry run** | `--dry-run` validates everything without sending |
| **Input validation** | Phone numbers, file paths, file extensions, dates |
| **Audit log** | Every send operation is logged in JSONL format |
| **Fail-safe recording** | Rate limit state recorded BEFORE send (not after) |

## Configuration

```yaml
# ~/.config/gowa/config.yaml
device_id: ""           # Default device JID
output: table           # Default output format (table | json | quiet)
risk_accepted: false    # Skip --accept-risk flag on send commands
timeout: 30s            # Default request timeout
```

### Environment Variables

| Variable | Maps to | Description |
|----------|---------|-------------|
| `GOWA_DEVICE_ID` | `device_id` | Default device JID |
| `GOWA_OUTPUT` | `output` | Default output format |
| `GOWA_RISK_ACCEPTED` | `risk_accepted` | Accept risk globally (useful for CI/CD) |
| `GOWA_TIMEOUT` | `timeout` | Default request timeout |

## Exit Codes

| Code | Meaning | Error Type |
|------|---------|------------|
| 0 | Success | — |
| 1 | General error, parse error, daemon not running | `general`, `parse_error`, `daemon_error` |
| 2 | Usage error, bad input | `usage_error`, `conflict` |
| 5 | Server/connection/WhatsApp error | `server_error`, `whatsapp_error` |
| 6 | Rate limited | `rate_limit` |
| 7 | Session expired (re-pair required) | `auth_error` |

## Files

```
~/.config/gowa/
├── config.yaml      # User configuration
├── session.db       # WhatsApp session (whatsmeow SQLite)
├── messages.db      # Message history (SQLite)
├── state.json       # Rate limiter state
├── audit.log        # Send operation log (JSONL)
├── daemon.pid       # Daemon PID file
├── daemon.log       # Daemon log output
├── daemon.lock      # Single-instance lock
├── daemon.token     # RPC auth token
└── gowa.sock        # Unix domain socket (daemon IPC)
```

## Building from Source

```bash
git clone https://github.com/murilloimparavel/gowa-cli
cd gowa-cli
go build -o gowa .
```

### Build with version info

```bash
go build -ldflags "\
  -X cmd.cliVersion=1.0.0 \
  -X cmd.cliCommit=$(git rev-parse --short HEAD) \
  -X cmd.cliDate=$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
  -o gowa .
```

### Run tests

```bash
go test ./...
go vet ./...
```

## License

[MIT](LICENSE)
