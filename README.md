<p align="center">
  <h1 align="center">GOWA CLI</h1>
  <p align="center">
    <strong>WhatsApp from your terminal. Built for AI agents and developers.</strong>
  </p>
  <p align="center">
    <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat&logo=go" alt="Go Version"></a>
    <a href="https://github.com/murilloimparavel/gowa-cli/releases"><img src="https://img.shields.io/github/v/release/murilloimparavel/gowa-cli?style=flat&color=blue" alt="Release"></a>
    <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-green.svg" alt="License"></a>
    <a href="https://github.com/murilloimparavel/gowa-cli/actions"><img src="https://img.shields.io/github/actions/workflow/status/murilloimparavel/gowa-cli/test.yml?label=tests" alt="Tests"></a>
    <a href="SKILL.md"><img src="https://img.shields.io/badge/AI_Agent-Ready-blue?style=flat&logo=data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHdpZHRoPSIyNCIgaGVpZ2h0PSIyNCIgdmlld0JveD0iMCAwIDI0IDI0IiBmaWxsPSJ3aGl0ZSI+PHBhdGggZD0iTTEyIDJDNi40OCAyIDIgNi40OCAyIDEyczQuNDggMTAgMTAgMTAgMTAtNC40OCAxMC0xMFMxNy41MiAyIDEyIDJ6bTAgMThjLTQuNDEgMC04LTMuNTktOC04czMuNTktOCA4LTggOCAzLjU5IDggOC0zLjU5IDgtOCA4eiIvPjwvc3ZnPg==" alt="AI Agent Ready"></a>
  </p>
</p>

<p align="center">
  Send messages, read chats, search contacts, manage groups — all from a single binary.<br>
  No Docker. No servers. No runtime dependencies. Just <code>gowa</code>.
</p>

---

## For AI Agents

> **Quick start for Claude Code, Codex, Cursor, Gemini, Copilot, Windsurf, and OpenCode.**

**Install + configure your agent in one command:**

```bash
curl -fsSL https://raw.githubusercontent.com/murilloimparavel/gowa-cli/main/scripts/install-skill.sh | bash
```

Or install manually:

```bash
brew install murilloimparavel/tap/gowa   # macOS/Linux
# or: go install github.com/murilloimparavel/gowa-cli@latest
```

**Agent quick start:**

```bash
gowa daemon status --json                                    # check connection
gowa chat list --json                                        # list chats
gowa chat search "keyword" --json                            # full-text search
gowa contact search "Alice" --json                           # find contact
gowa send text --to 5511999999999 "Hello" --json --accept-risk  # send message
gowa send text --to 5511999999999 "test" --dry-run --json    # validate only
```

**Resources:**
- [`SKILL.md`](SKILL.md) — Full agent skill manifest with all commands and safety constraints
- [`gowa.tools.json`](gowa.tools.json) — Machine-readable tool schema (31 KB, every command/flag/exit code)
- [`agent-configs/`](agent-configs/) — Pre-built config files for 7 AI coding agents

**Exit codes:** 0=success, 1=error, 2=bad input, 3=not found, 4=no permission, 5=connection error, 6=rate limited, 7=session expired

---

## Why GOWA CLI?

Most WhatsApp automation tools are either send-only scripts, heavyweight Docker stacks, or fragile Node.js wrappers. GOWA CLI is different:

- **Single binary** — compiles to one ~32 MB executable. Drop it anywhere, run it.
- **Bidirectional** — send *and* read messages, search history, track unread chats.
- **Agent-native** — JSON output, semantic exit codes, structured errors, dry-run mode, and a machine-readable manifest (`gowa.tools.json`) designed for AI agents from day one.
- **Safety-first** — rate limiter, circuit breaker, audit log, risk acknowledgment gate, and typing simulation to protect your account.
- **Daemon architecture** — persistent background connection via Unix socket. Commands execute in milliseconds, not seconds.

### How it compares

| Feature | GOWA CLI | mudslide | yowsup | wppconnect |
|---------|----------|----------|--------|------------|
| Language | Go (single binary) | Node.js | Python | Node.js |
| Read messages | Yes | No | Yes | Yes |
| Full-text search | Yes (FTS5) | No | No | No |
| Background daemon | Yes | No | No | Partial |
| Rate limiter | Built-in | No | No | No |
| Agent integration | Native (JSON, exit codes, manifest) | No | No | No |
| External dependencies | None | Node.js 22+ | Python 2/3 | Node.js, Chrome |

---

## Quick Start

```bash
# Install
go install github.com/murilloimparavel/gowa-cli@latest

# Pair your WhatsApp account (one-time, interactive)
gowa pair

# Start the background daemon
gowa daemon start

# Send a message
gowa send text --to 5511999999999 "Hello from GOWA!" --accept-risk

# List your chats
gowa chat list --json

# Search across all messages
gowa chat search "meeting tomorrow" --json

# Search contacts
gowa contact search "John" --json
```

---

## Table of Contents

- [For AI Agents](#for-ai-agents)
- [Installation](#installation)
- [Commands](#commands)
- [Architecture](#architecture)
- [Agent Integration](#agent-integration)
- [Safety](#safety)
- [Configuration](#configuration)
- [Exit Codes](#exit-codes)
- [Files](#files)
- [Building from Source](#building-from-source)
- [Testing](#testing)
- [Contributing](#contributing)
- [Disclaimer](#disclaimer)
- [License](#license)
- [Author](#author)

---

## Installation

### From source (recommended)

```bash
go install github.com/murilloimparavel/gowa-cli@latest
```

Requires [Go 1.25+](https://go.dev/dl/).

### Pre-built binaries

Download from [GitHub Releases](https://github.com/murilloimparavel/gowa-cli/releases) for Linux (amd64/arm64), macOS (Intel/Apple Silicon), and Windows.

### Cross-compile

```bash
GOOS=linux   GOARCH=arm64 go build -o gowa-linux-arm64 .
GOOS=darwin  GOARCH=arm64 go build -o gowa-darwin-arm64 .
GOOS=windows GOARCH=amd64 go build -o bin/gowa.exe ./cmd/gowa/cmd/gowa
```

---

## Commands

### Pairing & Session

| Command | Description |
|---------|-------------|
| `gowa pair` | Link WhatsApp via QR code (interactive terminal required) |
| `gowa pair --phone +5511999999999` | Link via phone number pairing code |
| `gowa pair --qr-file qr.png` | Save QR as PNG for remote/headless pairing |
| `gowa pair --force` | Re-pair even if already linked |
| `gowa logout` | Unlink WhatsApp session |
| `gowa logout --purge` | Unlink and delete all local data |

### Daemon

The daemon is a background process that keeps your WhatsApp connection alive. All other commands talk to it via a local Unix socket.

| Command | Description |
|---------|-------------|
| `gowa daemon start` | Start the background daemon |
| `gowa daemon start --foreground` | Run in foreground (useful for containers) |
| `gowa daemon stop` | Gracefully stop the daemon |
| `gowa daemon status` | Connection state, uptime, circuit breaker, rate limits |
| `gowa daemon logs` | Show recent daemon log output |

### Messaging

| Command | Description |
|---------|-------------|
| `gowa send text --to JID "message"` | Send a text message |
| `gowa send image --to JID --file photo.jpg` | Send an image with optional `--caption` |
| `gowa send file --to JID --file doc.pdf` | Send a document |
| `gowa send text --to-file contacts.txt "msg"` | Batch send to multiple recipients (one JID per line) |
| `gowa send text --dry-run --to JID "msg"` | Validate everything without actually sending |
| `echo "msg" \| gowa send text --to JID` | Pipe message via stdin (up to 64 KB) |

All send commands require the `--accept-risk` flag (or `risk_accepted: true` in config).

### Chats & Contacts

| Command | Description |
|---------|-------------|
| `gowa chat list` | List recent conversations |
| `gowa chat list --limit 10 --json` | Limit results, output as JSON |
| `gowa chat messages JID` | Message history for a specific chat |
| `gowa chat messages JID --since 2024-01-01T00:00:00Z` | Filter by date range (`--since`, `--until`) |
| `gowa chat messages JID --search "keyword"` | Search within a specific chat |
| `gowa chat unread` | List chats with unread messages |
| `gowa chat read JID` | Mark a chat as read |
| `gowa chat search "query"` | Full-text search across all messages (FTS5) |
| `gowa contact list` | List all WhatsApp contacts |
| `gowa contact search "name"` | Search contacts by name or phone number |

### Group Management

| Command | Description |
|---------|-------------|
| `gowa group list` | List all joined groups |
| `gowa group list --name "dev" --json` | Filter by name, output as JSON |
| `gowa group info JID` | Show group details (name, description, created) |
| `gowa group info JID --members` | Include member list |
| `gowa group info JID --members --role admin` | Filter members by role |
| `gowa group create "Team" --members 55119...,55118...` | Create a group with initial members |
| `gowa group leave JID` | Leave a group (irreversible, requires `--accept-risk`) |
| `gowa group invite-link JID` | Get group invite link |
| `gowa group invite-link JID --reset` | Reset (regenerate) the invite link |
| `gowa group join LINK` | Join a group via invite link or code |

> To send messages to a group, use `gowa send text --to <group-jid>` with any `@g.us` JID.

### Utility

| Command | Description |
|---------|-------------|
| `gowa device status` | Show device connection info |
| `gowa version` | Print version, commit hash, build date |
| `gowa completion bash\|zsh\|fish\|powershell` | Generate shell completions |

### Global Flags

| Flag | Description |
|------|-------------|
| `--json` | Structured JSON output on stdout |
| `--quiet` | Bare values only (for `$(...)` subshells and pipes) |
| `--no-color` | Disable colored output |
| `--timeout DURATION` | Request timeout (default: `30s`) |
| `--device JID` | Override default device JID |

---

## Architecture

```
┌───────────────────────────────────────────────────────────┐
│                     CLI Process                           │
│   gowa send / chat / contact / group → DaemonClient      │
│        ↓ Unix Socket (JSON-RPC 2.0, token auth)          │
├───────────────────────────────────────────────────────────┤
│                    Daemon Process                         │
│   WhatsApp ← whatsmeow (WebSocket, E2E encrypted)        │
│   Messages → SQLite msgstore (WAL mode, FTS5 search)     │
│   Safety  → rate limiter, circuit breaker, audit log      │
└───────────────────────────────────────────────────────────┘
```

### How it works

1. **`gowa pair`** — one-time WhatsApp linking via QR code or phone number.
2. **`gowa daemon start`** — a background process holds the WhatsApp WebSocket connection open, saves incoming messages to a local SQLite database, and handles reconnection automatically.
3. **All other commands** are short-lived clients that talk to the daemon via a Unix domain socket using JSON-RPC 2.0 with token authentication.
4. **Incoming messages** are persisted automatically — you can search them later without keeping the CLI open.
5. **Graceful shutdown** flushes the SQLite WAL, drains in-flight RPCs, and persists the session cleanly.

### Project structure

```
gowa-cli/
├── cmd/                          # Cobra command definitions (one file per group)
│   ├── root.go                   # Root command, RunContext, global flags
│   ├── pair.go                   # QR/phone pairing
│   ├── daemon.go                 # daemon start|stop|status|logs
│   ├── send.go                   # send text|image|file
│   ├── chat.go                   # chat list|messages|search|read|unread
│   ├── contact.go                # contact list|search
│   ├── group.go                  # group list|info|create|leave|invite-link|join
│   ├── device.go                 # device status
│   ├── logout.go                 # logout [--purge]
│   ├── version.go                # version
│   └── completion.go             # shell completions
│
├── internal/
│   ├── whatsapp/                 # whatsmeow wrapper (connection, send, groups, JID parsing)
│   ├── daemon/                   # Background daemon (lifecycle, JSON-RPC server, client, locking)
│   ├── safety/                   # Rate limiter, circuit breaker, validation, audit log, state
│   ├── msgstore/                 # SQLite message/chat/contact store with FTS5
│   ├── config/                   # Viper-based configuration
│   ├── output/                   # Formatters (table, JSON, quiet) with field filtering
│   ├── clierr/                   # Structured error types with semantic exit codes
│   └── service/                  # Business logic layer (Messenger interface)
│
├── tests/
│   └── e2e-test.sh               # 46-test automated E2E battery
│
├── docs/                         # Architecture, PRD, best practices, connection flow
├── gowa.tools.json               # Machine-readable agent discovery manifest
├── main.go                       # Entry point
├── go.mod / go.sum               # Dependencies
├── CHANGELOG.md                  # Release history
├── CONTRIBUTING.md               # Contribution guide (EN/PT/ES)
├── SECURITY.md                   # Security policy (EN/PT/ES)
├── CREDITS.md                    # Acknowledgments
└── LICENSE                       # MIT
```

### Key design decisions

| Decision | Rationale |
|----------|-----------|
| **Go + single binary** | Zero runtime dependencies, cross-compile to any OS/arch, small container images |
| **whatsmeow (embedded)** | Pure Go WhatsApp multi-device protocol — no Docker, no REST server, no Node.js |
| **Daemon + Unix socket** | Persistent connection = millisecond command latency, automatic message reception |
| **SQLite with WAL + FTS5** | Fast full-text search across message history, crash-safe writes, zero config |
| **Pure Go SQLite driver** | No CGO dependency — truly portable single binary |
| **JSON-RPC 2.0** | Standard protocol, easy to debug, extensible method registry |
| **Three output formats** | Table (humans), JSON (agents), Quiet (shell scripts) |
| **Fail-safe rate recording** | State written *before* send — crash can't bypass limits |

---

## Agent Integration

GOWA CLI is designed from the ground up for AI agents (Claude Code, Cursor, Codex, and others).

### Structured output

Every command supports `--json` for machine-readable output on stdout:

```bash
# List chats as JSON
gowa chat list --json
# → [{"jid": "5511999999999@s.whatsapp.net", "name": "Alice", "unread_count": 2, ...}, ...]

# Send a message and get the result
gowa send text --to 5511999999999 "Hello" --json --accept-risk
# → {"message_id": "3EB0A1B2C3D4", "status": "sent"}

# Errors go to stderr as structured JSON
gowa send text --to invalid "test" --json --accept-risk 2>&1 >/dev/null
# → {"error": true, "type": "usage_error", "code": 2, "message": "...", "recovery": "Use E.164 format: 5511999999999"}
```

### Semantic exit codes

| Code | Meaning | Agent action |
|------|---------|--------------|
| 0 | Success | Parse output, proceed |
| 1 | General error / daemon not running | Check daemon, retry |
| 2 | Bad input / usage error | Fix command, don't retry |
| 3 | Not found (group/contact) | Handle missing resource |
| 4 | Permission error (not admin) | Skip or escalate |
| 5 | Connection / WhatsApp error | Retry with backoff |
| 6 | Rate limited | Wait (check `recovery` field for timing), then retry |
| 7 | Session expired | Prompt user to run `gowa pair` |

### Quiet mode for shell scripts

```bash
# Get just the message ID
msg_id=$(gowa send text --to 5511999999999 "test" --quiet --accept-risk)

# Get JIDs one per line
gowa chat list --quiet | while read -r jid; do
  gowa send text --to "$jid" "Broadcast" --accept-risk
done
```

### Dry-run mode

Validate commands without sending or consuming rate limits:

```bash
gowa send text --to 5511999999999 "test" --dry-run --json
# Validates phone, message, flags — returns success/error without side effects
```

### Auto-detection

When stdout is piped (not a TTY), GOWA automatically switches to JSON output — no flag needed:

```bash
gowa chat list | jq '.[0].jid'  # Automatically JSON
```

### Agent discovery manifest

The `gowa.tools.json` file (31 KB) provides a complete, machine-readable description of every command, flag, output field, exit code, and safety constraint. Agents can parse it to dynamically build tool definitions:

```bash
# Discover all commands
cat gowa.tools.json | jq '.commands[].name'

# Get schema for a specific command
cat gowa.tools.json | jq '.commands[] | select(.name == "send text")'
```

### Example: full agent workflow

```bash
# 1. Ensure daemon is running
gowa daemon start

# 2. Check connection
gowa daemon status --json | jq '.whatsapp_connected'

# 3. Find a contact
jid=$(gowa contact search "Alice" --json | jq -r '.[0].jid')

# 4. Send a message
gowa send text --to "$jid" "Your report is ready." --json --accept-risk

# 5. Check for replies
gowa chat messages "$jid" --since 2024-01-15T00:00:00Z --json
```

---

## Safety

GOWA CLI enforces multiple layers of protection to prevent WhatsApp account bans:

| Layer | Details |
|-------|---------|
| **Rate limiter** | 3 messages/minute, 30/hour, 200/day — atomic check-and-record under file lock (TOCTOU-safe) |
| **Group rate limiter** | 5 create/join operations per hour, 20 per day |
| **Circuit breaker** | 5 connection failures in 30 minutes triggers a 30-minute cooldown |
| **Risk acknowledgment** | `--accept-risk` flag required for all send operations (or `risk_accepted: true` in config) |
| **Typing simulation** | Composing indicator sent before text messages (mimics human behavior) |
| **Batch delays** | Randomized 1–5 second delay between recipients in batch mode |
| **Dry-run mode** | `--dry-run` validates everything without sending or recording to rate limits |
| **Input validation** | Phone numbers (E.164), file paths, file extensions, dates (RFC 3339), group JIDs, group names |
| **Audit log** | Every send operation logged in JSONL format with file locking and automatic rotation (1 MB) |
| **Fail-safe recording** | Rate limit state recorded *before* the send — a crash cannot bypass limits |
| **Graceful shutdown** | Session flushed on SIGTERM, WAL checkpointed, in-flight RPCs drained (5s timeout) |

### Rate limit status

```bash
gowa daemon status --json | jq '.rate_limit'
# → {"minute": {"used": 1, "limit": 3}, "hour": {"used": 5, "limit": 30}, "day": {"used": 12, "limit": 200}}
```

---

## Configuration

### Config file

```yaml
# ~/.config/gowa/config.yaml
device_id: ""           # Default device JID
output: table           # Default format: table | json | quiet
risk_accepted: false    # Skip --accept-risk on send commands
timeout: 30s            # Request timeout (Go duration format)
```

### Environment variables

| Variable | Description | Overrides |
|----------|-------------|-----------|
| `GOWA_DEVICE_ID` | Default device JID | `device_id` in config |
| `GOWA_OUTPUT` | Default output format | `output` in config |
| `GOWA_RISK_ACCEPTED` | Accept risk globally (`true` for CI/CD) | `risk_accepted` in config |
| `GOWA_TIMEOUT` | Request timeout | `timeout` in config |

### Precedence

CLI flags > environment variables > config file > defaults.

---

## Exit Codes

| Code | Meaning | CLIError types |
|------|---------|----------------|
| 0 | Success | — |
| 1 | General error / daemon not running | `general`, `parse_error`, `daemon_error` |
| 2 | Bad input / usage error | `usage_error`, `conflict` |
| 3 | Not found | `not_found` |
| 4 | Permission error | `permission_error` |
| 5 | Connection / WhatsApp error | `server_error`, `whatsapp_error` |
| 6 | Rate limited | `rate_limit` |
| 7 | Session expired (re-pair required) | `auth_error` |

When `--json` is active, errors are written to stderr as structured JSON:

```json
{
  "error": true,
  "type": "rate_limit",
  "code": 6,
  "message": "Rate limit exceeded: 3 sends per minute",
  "recovery": "Wait 45 seconds before retrying"
}
```

---

## Files

All state is stored locally in `~/.config/gowa/`:

```
~/.config/gowa/
├── config.yaml      # User configuration (YAML, 0600)
├── session.db       # WhatsApp session — encrypted by whatsmeow (Signal protocol)
├── messages.db      # Message/chat/contact store (SQLite, WAL mode, FTS5)
├── state.json       # Rate limiter state (JSON, file-locked via flock)
├── audit.log        # Send operation audit trail (JSONL, 1 MB rotation, 3 backups)
├── daemon.pid       # Daemon process ID
├── daemon.log       # Daemon structured logs (JSON, 5 MB rotation, 3 backups)
├── daemon.lock      # Single-instance lock (flock)
├── daemon.token     # RPC authentication token (random 32-byte, 0600)
└── gowa.sock        # Unix domain socket (JSON-RPC 2.0)
```

---

## Building from Source

```bash
git clone https://github.com/murilloimparavel/gowa-cli
cd gowa-cli
go build -o bin/gowa ./cmd/gowa
```

### Build with version info

```bash
go build -ldflags "\
  -X cmd.cliVersion=$(git describe --tags --always) \
  -X cmd.cliCommit=$(git rev-parse --short HEAD) \
  -X cmd.cliDate=$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
  -o gowa .
```

### Optimize binary size

```bash
go build -ldflags="-s -w" -o gowa .   # ~24 MB (strips debug symbols)
```

### Requirements

| Tool | Version | Notes |
|------|---------|-------|
| Go | 1.25+ | Required by whatsmeow |
| Git | Any | For version injection |
| CGO | Not needed | Pure Go SQLite driver |

---

## Testing

### Unit tests

```bash
go test ./...                    # Run all tests
go test ./internal/safety/...    # Test specific package
go vet ./...                     # Static analysis
go fmt ./...                     # Format check
```

### Test coverage

```bash
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
```

| Package | Coverage | Focus |
|---------|----------|-------|
| `internal/safety` | ~73% | Rate limiter, circuit breaker, validation, state persistence |
| `internal/msgstore` | ~78% | CRUD, FTS5 search, upsert logic, schema |
| `internal/output` | ~62% | All three formatters, field filtering, auto-detection |
| `internal/daemon` | ~25% | RPC server/client, locking, PID management |
| `internal/whatsapp` | ~13% | JID parsing, error mapping, group error translation |

### E2E tests

```bash
# Requires paired WhatsApp and built binary
bash tests/e2e-test.sh [DESTINATION_PHONE]
```

The E2E battery covers **46 automated tests** across 8 suites: basic CLI, daemon management, device status, contacts, chats, messaging, safety/rate limiting, and output modes.

---

## Contributing

We welcome contributions from everyone. See [CONTRIBUTING.md](CONTRIBUTING.md) for the full guide in English, Portuguese, and Spanish.

**Quick version:**

```bash
git clone https://github.com/YOUR_USERNAME/gowa-cli.git
cd gowa-cli
go build -o bin/gowa ./cmd/gowa
go test ./...
go fmt ./... && go vet ./...
```

**Safety-first rule:** PRs that bypass the rate limiter, weaken input validation, or skip audit logging will not be merged.

---

## Disclaimer

> **This tool uses an unofficial WhatsApp API.** It is not endorsed, certified, or affiliated with WhatsApp or Meta in any way. Using unofficial APIs may violate [WhatsApp's Terms of Service](https://www.whatsapp.com/legal/terms-of-service) and could result in your account being temporarily or permanently banned.
>
> **Use at your own risk.** We strongly recommend:
> - Using a **dedicated phone number** (not your primary account)
> - Keeping message volume **low and human-like**
> - Respecting the built-in rate limits
> - For production/business use, consider the [official WhatsApp Business API](https://business.whatsapp.com/)
>
> The `--accept-risk` flag exists to ensure you consciously acknowledge this risk before every send operation.

---

## License

[MIT](LICENSE) — see [CREDITS.md](CREDITS.md) for full acknowledgments.

---

## Author

<table>
  <tr>
    <td>
      <strong>Murillo Alves</strong><br>
      Full-stack developer & AI automation architect<br><br>
      <a href="https://murilloalves.com.br">murilloalves.com.br</a><br>
      <a href="https://github.com/murilloimparavel">GitHub</a> ·
      <a href="https://www.linkedin.com/in/murillogrowth/">LinkedIn</a> ·
      <a href="https://instagram.com/murillogrowth">Instagram</a>
    </td>
  </tr>
</table>

Built with [Claude Code](https://claude.ai) and orchestrated by [AIOS-Core](https://github.com/murilloimparavel/aios-core).
