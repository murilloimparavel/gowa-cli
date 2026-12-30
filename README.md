<p align="center">
  <h1 align="center">GOWA CLI</h1>
  <p align="center">
    <img src="docs/project/logo.svg" width="200" alt="GOWA Logo">
  </p>
  <p align="center">
    <strong>WhatsApp from your terminal. Built for AI agents and developers.</strong>
  </p>
  <p align="center">
    <a href="README.md">🇺🇸 English</a> | 
    <a href="README.pt-br.md">🇧🇷 Português</a> | 
    <a href="README.es.md">🇪🇸 Español</a> |
    <a href="README.hi.md">🇮🇳 हिन्दी</a>
  </p>
  <p align="center">
    <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat&logo=go" alt="Go Version"></a>
    <a href="https://github.com/murilloimparavel/gowa-cli/releases"><img src="https://img.shields.io/github/v/release/murilloimparavel/gowa-cli?style=flat&color=blue" alt="Release"></a>
    <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-green.svg" alt="License"></a>
    <a href="https://github.com/murilloimparavel/gowa-cli/actions"><img src="https://img.shields.io/github/actions/workflow/status/murilloimparavel/gowa-cli/ci.yml?label=CI" alt="CI"></a>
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

**Agent quick start:**

```bash
gowa context --json                                          # get full system state
gowa daemon status --json                                    # check connection
gowa chat list --json                                        # list chats
gowa chat search "keyword" --json                            # full-text search
gowa contact search "Alice" --json                           # find contact
gowa send text --to 5511999999999 "Hello" --json --accept-risk  # send message
```

**Resources:**
- [`SKILL.md`](SKILL.md) — Full agent skill manifest with all commands and safety constraints
- [`gowa.tools.json`](gowa.tools.json) — Machine-readable tool schema (34 KB, every command/flag/exit code)
- [ROADMAP v1.1.0](docs/project/ROADMAP_V1.1.md) — Future agentic features (Webhooks, Spawners)

---

## Why GOWA CLI?

- **Single binary** — Pure Go, no runtime dependencies.
- **Agent-native** — JSON output, semantic exit codes, structured errors, and `gowa context`.
- **Safety-first** — Rate limiter, circuit breaker, audit log, and typing simulation.
- **Daemon architecture** — Millisecond command latency via Unix socket.

---

## Installation

### From source (recommended)

```bash
go install github.com/murilloimparavel/gowa-cli@latest
```

### Pre-built binaries

Download from [GitHub Releases](https://github.com/murilloimparavel/gowa-cli/releases).

---

## Commands Summary

### Core & Session
| Command | Description |
|---------|-------------|
| `gowa pair` | Link WhatsApp via QR code |
| `gowa context` | **State dump for AI agents (highly recommended)** |
| `gowa account [add\|list\|use\|remove]` | Manage multiple WhatsApp profiles |
| `gowa logout [--purge]` | Unlink session and delete data |

### Daemon
| Command | Description |
|---------|-------------|
| `gowa daemon [start\|stop\|status\|logs]` | Manage background connection process |

### Messaging
| Command | Description |
|---------|-------------|
| `gowa send text` | Send text messages (supports `--reply`, `--dry-run`) |
| `gowa send [image\|file\|voice]` | Send media files |
| `gowa send reaction` | Add/remove emoji reactions |
| `gowa send edit` | Edit previously sent messages |
| `gowa send delete` | Revoke sent messages |
| `gowa send forward` | Forward messages between chats |

### Chats & Contacts
| Command | Description |
|---------|-------------|
| `gowa chat [list\|unread\|read\|mark-read]` | Manage conversations |
| `gowa chat messages JID` | Fetch message history |
| `gowa chat wait JID --wait 90s --json` | [Wait for inbound messages in one chat](docs/agent-wait.md) |
| `gowa chat search "query"` | Global full-text search (FTS5) |
| `gowa chat [archive\|pin\|mute]` | Organize your inbox |
| `gowa contact [list\|search]` | Manage WhatsApp contacts |
| `gowa alias [set\|list\|remove]` | Named shortcuts for JIDs |

### Advanced
| Command | Description |
|---------|-------------|
| `gowa group [info\|list\|create\|leave\|join]` | Group management |
| `gowa channel [list\|messages\|sub\|unsub]` | Subscribe to newsletters |
| `gowa privacy [list\|set\|check]` | Per-JID read/write access control |
| `gowa media download` | Download files from messages |
| `gowa sync [history\|status]` | Control server synchronization |
| `gowa doctor [--fix]` | Diagnose system and connection health |

---

## Architecture & Safety

GOWA CLI uses a **stateless CLI client** communicating with a **background daemon** via Unix Domain Sockets. It embeds `whatsmeow` for the protocol and `SQLite` for message persistence.

**Safety Layers:**
- Atomic Rate Limiting (3/min, 30/hr, 200/day)
- Connection Circuit Breaker
- Typing simulation (Human-like behavior)
- Mandatory `--accept-risk` flag for all write operations

---

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

```bash
make build && make test && make lint
```

---

## License

[MIT](LICENSE). Created by [Murillo Alves](https://murilloalves.com.br).
