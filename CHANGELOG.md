# Changelog

All notable changes to GOWA CLI will be documented in this file.

Format based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
adhering to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.0.0] — 2026-04-05

### Added — Wave 1: Distribution & Discoverability
- `.goreleaser.yaml` — cross-platform builds (linux/darwin amd64+arm64, windows/amd64)
- CI/CD pipelines — `ci.yml` (build/test/lint on push/PR), `release.yml` (GoReleaser on tags)
- Homebrew tap — `brew install murilloimparavel/tap/gowa`
- Scoop bucket — Windows package manager support
- `SKILL.md` — agent skill manifest for awesome-agent-skills submission
- `install-skill.sh` — multi-agent installer (Claude Code, Codex, Cursor, Gemini, Copilot, Windsurf, OpenCode)
- `agent-configs/` — pre-built config files for 7 AI coding agents
- `gowa context` — aggregated state dump optimized for LLM context windows (daemon, rate limits, chats, config)
- README "For AI Agents" section with quick start, badges, and discovery links

### Added — Wave 2: Safety & Privacy
- **Read-only mode** — `--read-only` flag / `GOWA_READ_ONLY` env blocks all write operations via Cobra annotations
- **Privacy constraints** — per-JID access control (full/read/none) with wildcard patterns, enforced at daemon RPC layer
- **Auto-presence simulation** — human-like online→composing→delay→send→paused→offline sequence (anti-ban)
- **Per-recipient rate limiting** — 5/hr, 20/day per JID + 50 unique recipients/day (on top of global 3/min, 30/hr, 200/day)
- **Enhanced audit log** — GDPR/LGPD compliant: sha256 JID hashing, `gowa audit export/purge/stats`, 90-day retention
- **Doctor command** — `gowa doctor` with 10 health checks (daemon, session, config, state, audit, rate limits, privacy, disk, socket, whatsmeow version) and `--fix` auto-repair

### Added — Wave 3: Agent Integration
- **MCP server** — `gowa mcp` starts stdio MCP server (mark3labs/mcp-go) with 22 tools + 7 gowa:// resources
  - 12 read tools (list_chats, search_messages, get_context, check_number, etc.)
  - 6 write tools (send_text, send_image, send_file, send_reaction, edit_message, delete_message)
  - 4 group tools (create_group, leave_group, get_invite_link, join_group)
- **Message reactions** — `gowa send reaction` with emoji/remove, incoming reactions stored and searchable
- **Message edit & delete** — `gowa send edit/delete` with correct waE2E protobuf construction
- **Voice notes (PTT)** — `gowa send voice` with 64-byte waveform generation, ogg native + ffmpeg conversion
- **Link preview auto-generation** — OGP metadata fetching, 5s timeout, 24h SQLite cache, `--no-preview`
- **NDJSON lifecycle events** — `gowa daemon start --events` streams 10 event types to stderr

### Added — Wave 4: Feature Parity & Beyond
- **Multi-account support** — `gowa account add/list/use/remove`, per-account isolation, `--account` flag, auto-migration
- **Chat state management** — `gowa chat archive/unarchive/pin/unpin/mute/unmute/mark-read`
- **JID aliasing** — `gowa alias set/list/remove`, resolved in parseJID before all operations
- **Multi-format output** — `--output jsonl|csv|tsv` + `--fields` column selection (backward-compatible with `--json`/`--quiet`)
- **Chat/message export** — `gowa chat export/export-all` with streaming pagination, formats: jsonl/json/csv/md
- **Message forwarding** — `gowa send forward` with ContextInfo.IsForwarded, raw proto storage
- **Business message parsing** — template, list, reply button, product, catalog, order types with FTS5 indexing
- **WhatsApp channels/newsletters** — `gowa channel list/messages/subscribe/unsubscribe`
- **Media download** — `gowa media download` single + batch, whatsmeow DownloadAny with decryption
- **History backfill** — `gowa sync history/status` via reconnection-based sync with dedup

## [0.6.0] — 2026-03-23

### Added
- `gowa group list` — List all joined WhatsApp groups with `--name` filter and `--limit`
- `gowa group info <jid>` — Show group details with `--members` and `--role` filter
- `gowa group create <name>` — Create groups with optional `--members`
- `gowa group leave <jid>` — Leave a group (requires `--accept-risk`)
- `gowa group invite-link <jid>` — Get/reset group invite link
- `gowa group join <link>` — Join group via invite link or code
- Group-specific rate limiting: 5/hour, 20/day for create/join operations
- New exit codes: 3 (not_found), 4 (permission_error)
- GroupManager interface for testable group operations
- Group-specific error translation (permission denied, not found, group full)
- Validation helpers: ValidateGroupJID, ValidateGroupName, ParseInviteCode

## [0.5.0] - 2026-03-23

### Added
- Incoming message persistence — daemon saves all received messages to SQLite msgstore
- Robust reconnect with handlers for all whatsmeow events (LoggedOut, TemporaryBan, StreamReplaced, etc.)
- Circuit breaker integration in daemon (5 failures/30min → 30min cooldown via AutoReconnectHook)
- Graceful shutdown with session persistence (container.Close flushes WAL, 5s handler drain, 10s hard deadline)
- `chat messages --since/--until/--search` filters now work at daemon level (were silently ignored)
- Rate limiter enforced at daemon RPC level (prevents bypass via direct socket access)
- `safety.rate-status` RPC method — query remaining rate limit quotas
- Log rotation via lumberjack (5MB max, 3 backups)
- SafeGo panic recovery on all daemon goroutines (with stack traces)
- State corruption auto-recovery (renames to .corrupted, resets to empty, logs to audit)
- Phone validation accepts `+` prefix, `@lid` JIDs (WhatsApp LID migration), and `@g.us` group JIDs
- `chat unread` command — list chats with unread messages
- `chat read` command — mark a chat as read
- `chat search` command — full-text search across all messages (FTS5)
- `contact list` command — list WhatsApp contacts
- `contact search` command — search contacts by name or phone
- E2E test battery (`tests/e2e-test.sh`) — 46 automated tests
- Architecture map documentation (`docs/architecture-map.md`)
- `gowa.tools.json` v0.5.0 — complete agent discovery manifest with all commands
- LID error detection with actionable recovery hint
- `SaveState()` now calls fsync before rename (crash safety)
- Connection status tracking (atomic): connected, reconnecting, banned, logged_out, keepalive_failing
- `daemon status` shows circuit breaker state and connection status

### Changed
- whatsmeow updated to v0.0.0-20260322 (latest)
- Validation errors now return exit code 2 (was 1)
- `--dry-run` initializes config so `risk_accepted` is respected
- `recoverPanic` in server now captures `debug.Stack()` stack traces
- README rewritten with complete command reference and safety documentation

### Removed
- `CheckRateLimit()` — superseded by atomic `CheckAndRecordSend()`
- `RecordSend()` — deprecated, replaced by `CheckAndRecordSend()`
- `UpdateLastMessage()` — covered by `UpsertChat()`
- `BindFlag()` — unused config method
- `message.search` RPC — duplicate of `chat.search`
- `prd.json`, `prompt.md`, `.antigravity/` — internal dev artifacts

### Fixed
- `ValidatePhone` was stripping JID suffix letters (`@s.whatsapp.net` → `@..`)
- `Server.Shutdown()` now drains in-flight RPC handlers (WaitGroup + 5s timeout)
- `ConnectFailure` events now record to circuit breaker
- Git history rewritten to use GitHub noreply email (privacy)

## [0.4.0] - 2026-03-21

### Added
- Embedded WhatsApp engine (whatsmeow) — no more Docker/REST dependency
- `gowa pair` command — QR code or phone number pairing
- `gowa daemon start|stop|status|logs` — background daemon management
- `gowa logout` command — clean WhatsApp unlink + session cleanup
- Local SQLite message store (`messages.db`)
- Circuit breaker for WhatsApp connection
- Token-based authentication for daemon Unix socket
- Structured JSON logging for daemon

### Changed
- Architecture: single binary with embedded WhatsApp (was REST API wrapper)
- `chat list` and `chat messages` now use daemon RPC (was REST API)
- `device status` now uses daemon RPC (was REST API)
- Error type moved from `internal/client` to `internal/clierr`
- Go minimum version: 1.25 (was 1.24)

### Removed
- REST API dependency (Docker, GOWA server no longer needed)
- `gowa auth login|status|logout` commands
- `gowa api` raw API escape hatch
- `gowa device list` and `gowa device login` (replaced by `gowa pair`)
- HTTP client (`internal/client/`)
- Basic auth handler (`internal/auth/`)
- REST services (`internal/service/{send,device,chat}.go`)
- Config keys: `api_url`, `username`, `password`

## [0.3.0] - 2026-03-19

### Added
- `--dry-run` flag for all send commands (preview without sending)
- `--to-file` flag for batch sending (one phone per line, 2s delay)
- `--timeout` global flag for configurable HTTP timeout (default 30s)
- `GOWA_RISK_ACCEPTED` environment variable support
- `GOWA_TIMEOUT` environment variable support
- Structured JSON error output on stderr when `--json` is active
- `FilterFields()` API for output field filtering
- `gowa.tools.json` machine-readable skill manifest for AI agent discovery
- Missing source files: main.go, auth module, formatter, JSON output, device/chat services

### Changed
- Renamed `--url` to `--api-url` in `auth login` (old flag deprecated but still works)
- "No results found" message now prints to stderr instead of stdout
- JSON formatter outputs `[]` for empty results instead of `null`
- Module path migrated from `github.com/synkra/gowa-cli` to `github.com/murilloimparavel/gowa-cli`

## [0.2.0] - 2026-03-19

### Added
- Rate limiter with persistent state (3/min, 30/hr, 200/day)
- `--accept-risk` gate for send operations
- Input validation: phone (E.164/JID), file path, file extension, RFC3339 dates
- Audit log at `~/.config/gowa/audit.log` (JSON Lines, 1MB rotation)
- Shell completions: `gowa completion bash|zsh|fish|powershell`
- Stdin pipe support: `echo "msg" | gowa send text --to NUMBER`
- Exit code 6 for rate limits (local + HTTP 429)
- Unit tests for client, output, and safety modules (76.5% coverage)

### Fixed
- Defer leak in HTTP client retry loop (connection leak)
- Duplicate flag definitions in send command
- `json.Unmarshal` errors silently ignored in auth and device commands

### Changed
- Unified output via Formatter in all commands (consistent --json/--quiet)
- POST `/send/*` operations no longer retry (prevents duplicate messages)

## [0.1.0] - 2026-03-18

### Added
- `gowa auth login|status|logout` — authentication management
- `gowa device list|use|login` — WhatsApp device management
- `gowa send text|image|file` — message sending
- `gowa chat messages` — chat history with date filters
- `gowa api` — raw API escape hatch
- `gowa version` — version information
- Configuration via `~/.config/gowa/config.yaml`
- HTTP client with retry and exponential backoff
- Output formatters: JSON, table, quiet
- Colored terminal output with `--no-color` option

[Unreleased]: https://github.com/murilloimparavel/gowa-cli/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/murilloimparavel/gowa-cli/compare/v0.6.0...v1.0.0
[0.6.0]: https://github.com/murilloimparavel/gowa-cli/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/murilloimparavel/gowa-cli/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/murilloimparavel/gowa-cli/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/murilloimparavel/gowa-cli/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/murilloimparavel/gowa-cli/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/murilloimparavel/gowa-cli/releases/tag/v0.1.0
