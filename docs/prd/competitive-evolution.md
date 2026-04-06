# PRD: Competitive Evolution — gowa-cli v0.7 through v1.0

> **Status:** Reviewed (5 reviewers: PM, Go Engineer, Scrum Master, Competitive Intel, Technical Editor)
> **Author:** Murillo Alves
> **Date:** 2026-04-05
> **Version:** gowa-cli 0.6.0 -> 1.0.0
> **Execution:** AIOS SDC YOLO mode with quality reviews per story

---

## 1. Executive Summary

This PRD defines the competitive evolution roadmap for gowa-cli from v0.6.0 (functional CLI with daemon architecture, safety layer, and FTS5 search) to v1.0.0 (the definitive WhatsApp CLI for AI agents and power users).

The roadmap is organized in 4 waves totaling 29 stories that address distribution, safety hardening, agent integration (MCP server + skill manifest), and feature parity with every significant competitor.

The competitive window is open now for three reasons: wacli (711 stars, main Go competitor) has reduced maintainer activity with 30 open PRs and 44 open issues since February 2026; whatsapp-mcp (5.5K stars) proved massive demand for AI-agent WhatsApp tooling; and no existing tool combines daemon architecture + safety layer + MCP server + multi-agent skill discovery.

Executing this PRD positions gowa-cli as the only WhatsApp CLI that is simultaneously safe for humans and natively consumable by any AI coding agent.

### Terminology

| Term | Meaning |
|------|---------|
| JID | Jabber ID — WhatsApp's internal identifier (e.g., `5511999999999@s.whatsapp.net`) |
| FTS5 | SQLite Full-Text Search 5 — built-in full-text search engine |
| MCP | Model Context Protocol — standard for AI agent tool integration |
| NDJSON | Newline-Delimited JSON — one JSON object per line |
| PTT | Push-to-Talk — WhatsApp voice note format |
| E.164 | International phone number format (digits only, e.g., `5511999999999`) |
| OGP | Open Graph Protocol — metadata standard for link previews |
| LGPD | Lei Geral de Proteção de Dados — Brazil's data protection law |

### Effort Scale

| Size | Duration | Example |
|------|----------|---------|
| S | ~0.5 day | Config file, README section, simple wrapper command |
| M | ~1 day | New command with 2-5 files, moderate logic |
| L | ~2-3 days | Cross-cutting concern, new subsystem |
| XL | ~4-5 days | Architectural change, new dependency, 10+ files |

---

## 2. Goals & Non-Goals

### Goals

| ID | Goal | Measurable By |
|----|------|---------------|
| G1 | Zero-friction install on macOS, Linux, Windows | `brew install`, `scoop install`, `go install` all work |
| G2 | Discoverable by every major AI coding agent | SKILL.md installed for 7 agents, listed on awesome-agent-skills |
| G3 | MCP server with full read/write WhatsApp access | 22 tools + 7 resources operational via `gowa mcp` |
| G4 | Safety layer that prevents account bans even under agent automation | Zero reported user bans during first 90 days, with all 4 safety mechanisms operational and tested |
| G5 | GDPR/LGPD-compliant audit trail | Hashed recipients, retention policy, purge command, export |
| G6 | Feature parity with wacli + wu-cli combined | Reactions, edit/delete, voice notes, multi-account, export |
| G7 | v1.0.0 release with semver stability guarantee | All Wave 1-3 stories done, Wave 4 at least 7 of 10 stories done |

### Non-Goals

| ID | Non-Goal | Reason |
|----|----------|--------|
| NG1 | REST API server mode | Wuzapi/Evolution API own this space; gowa is CLI+MCP |
| NG2 | Web dashboard / GUI | Out of scope; agents and power users use CLI |
| NG3 | WhatsApp Business Cloud API integration | Different protocol, different product |
| NG4 | Bot framework / auto-reply engine | gowa is a tool, not a bot; agents compose behavior externally |
| NG5 | Message scheduling / queue system | Agents handle scheduling; gowa executes on demand |
| NG6 | End-to-end encryption key export | Security risk, legal gray area |

---

## 3. Implementation Waves

### Wave 1: Distribution & Discoverability (3-4 days)

**Objective:** Make gowa-cli installable in under 60 seconds on any platform, and discoverable by every AI coding agent without manual configuration.

**Version bump:** 0.6.0 -> 0.7.0

---

#### Story 1.1: GoReleaser + CI/CD Pipeline

**Priority:** P0
**Effort:** M
**Dependencies:** None
**Acceptance Criteria:**
- [ ] `.goreleaser.yaml` produces binaries for linux/amd64, linux/arm64, darwin/amd64, darwin/arm64, windows/amd64
- [ ] Build uses pure Go (`CGO_ENABLED=0`) with `-trimpath` and version ldflags
- [ ] `.github/workflows/ci.yml` runs `go vet`, `go test ./...`, and `golangci-lint` on push/PR
- [ ] `.github/workflows/release.yml` triggers on `v*` tags, runs GoReleaser, uploads artifacts to GitHub Releases
- [ ] Release includes checksums file and changelog from conventional commits
- [ ] CI passes on current codebase before merging

**Files to Create/Modify:**
- `.goreleaser.yaml` -- GoReleaser config (builds, archives, checksum, changelog)
- `.github/workflows/ci.yml` -- CI pipeline (test, vet, lint)
- `.github/workflows/release.yml` -- Release pipeline (goreleaser)
- `.golangci.yml` -- Linter config (minimal, no false positives on first run)

**Technical Notes:**
- Use `modernc.org/sqlite` (already in go.mod) so CGO_ENABLED=0 works. No special build flags needed.
- GoReleaser `builds[0].env: [CGO_ENABLED=0]` and `flags: [-trimpath]`
- Ldflags: `-s -w -X main.version={{.Version}} -X main.commit={{.ShortCommit}} -X main.date={{.Date}}`
- Note: version variables are in `cmd/gowa/main.go` (package main), set via `cmd.SetVersion()`. Verify exact variable names in `cmd/gowa/main.go` before implementing.
- Archive format: `tar.gz` for linux/darwin, `zip` for windows
- Changelog: `use: git`, `filters.exclude: ['^docs:', '^test:', '^chore:']`

---

#### Story 1.2: Homebrew Tap

**Priority:** P0
**Effort:** S
**Dependencies:** Story 1.1
**Acceptance Criteria:**
- [ ] Separate repo `murilloimparavel/homebrew-tap` exists with correct directory structure
- [ ] `.goreleaser.yaml` includes `brews` section pointing to the tap repo
- [ ] `brew tap murilloimparavel/tap && brew install gowa` works on macOS and Linux
- [ ] Formula includes `test` block that runs `gowa version`
- [ ] Scoop bucket manifest generated in GoReleaser for Windows users

**Files to Create/Modify:**
- `.goreleaser.yaml` -- Add `brews` and `scoop` sections
- `murilloimparavel/homebrew-tap/Formula/gowa.rb` -- Auto-generated by GoReleaser (external repo)

**Technical Notes:**
- GoReleaser `brews[0].repository.owner: murilloimparavel`, `name: tap`
- GoReleaser `brews[0].homepage`, `description`, `license` from project metadata
- Scoop: GoReleaser `scoops[0].repository.owner: murilloimparavel`, `bucket: scoop-bucket`
- Test block: `system "#{bin}/gowa", "version"`

---

#### Story 1.3: SKILL.md + install-skill.sh (Agent Discovery)

**Priority:** P0
**Effort:** M
**Dependencies:** None
**Acceptance Criteria:**
- [ ] `SKILL.md` exists at repo root with YAML frontmatter (name, version, description, tools, install command)
- [ ] `install-skill.sh` detects OS/arch, downloads correct binary from GitHub Releases, installs to PATH
- [ ] `install-skill.sh` supports 7 agents: Claude Code, Codex, Cursor, Gemini Code Assist, GitHub Copilot, Windsurf, OpenCode
- [ ] For Claude Code: creates `.claude/commands/gowa.md` with slash command definitions
- [ ] For Cursor: creates `.cursor/rules/gowa.mdc` with tool definitions
- [ ] For Codex: creates `codex.md` agent instructions
- [ ] Script is idempotent (safe to run multiple times)
- [ ] `SKILL.md` is ready for submission to `anthropics/awesome-agent-skills`

**Files to Create/Modify:**
- `SKILL.md` -- Agent skill manifest with YAML frontmatter
- `install-skill.sh` -- Multi-agent installer script
- `agent-configs/claude-code.md` -- Claude Code slash commands
- `agent-configs/cursor.mdc` -- Cursor rules file
- `agent-configs/codex.md` -- Codex agent instructions
- `agent-configs/gemini.md` -- Gemini Code Assist config
- `agent-configs/copilot.md` -- GitHub Copilot instructions
- `agent-configs/windsurf.md` -- Windsurf rules
- `agent-configs/opencode.md` -- OpenCode config

**Technical Notes:**
- SKILL.md frontmatter format per awesome-agent-skills spec: `name`, `version`, `one_liner`, `install`, `tools` (array of tool names from gowa.tools.json), `mcp` (optional, points to `gowa mcp`)
- install-skill.sh: detect agent by checking for `.claude/`, `.cursor/`, `.codex/` etc. in working directory
- Binary install: `curl -fsSL https://github.com/murilloimparavel/gowa-cli/releases/latest/download/gowa_$(uname -s)_$(uname -m).tar.gz | tar xz`
- Fallback: `go install github.com/murilloimparavel/gowa-cli@latest`

---

#### Story 1.4: README "For AI Agents" Section

**Priority:** P1
**Effort:** S
**Dependencies:** Story 1.3
**Acceptance Criteria:**
- [ ] README.md has a prominent "For AI Agents" section above the human-oriented docs
- [ ] Section includes: one-line install, `gowa.tools.json` link, `SKILL.md` link, MCP server setup, exit code table
- [ ] Section includes a "Quick Start for Agents" code block showing: install, pair, send, search, list chats
- [ ] `gowa.tools.json` is referenced as the canonical machine-readable tool manifest

**Files to Create/Modify:**
- `README.md` -- Add "For AI Agents" section

**Technical Notes:**
- Position the agent section right after the badges/header, before "Installation" for humans
- Include a badge: `![Agent Ready](https://img.shields.io/badge/AI_Agent-Ready-blue)`
- Reference gowa.tools.json for agent auto-discovery (already exists at repo root)

---

#### Story 1.5: Context Command (`gowa context`)

**Priority:** P1
**Effort:** M
**Dependencies:** None
**Acceptance Criteria:**
- [ ] `gowa context` outputs aggregated state dump optimized for LLM context windows
- [ ] Output includes: daemon status, paired device info, rate limit state, recent chats (last 10), contact count, group count, config summary
- [ ] Output format: structured JSON when `--json`, human-readable summary when table mode
- [ ] Sections are independently toggleable: `--daemon`, `--rate-limit`, `--chats`, `--config`
- [ ] Data that requires daemon uses daemon RPC; offline sections (config, rate-limit) work without daemon
- [ ] Exit code 0 even if daemon is offline (reports daemon_status: "offline" in output)

**Files to Create/Modify:**
- `cmd/context.go` -- New Cobra command `context` with section flags
- `internal/daemon/client.go` -- Add `Context()` RPC method if not exists

**Technical Notes:**
- Pattern from eddmann/whatsapp-cli: single command that dumps everything an LLM needs to understand current state
- Sections: daemon (pid, uptime, connected_jid), rate_limit (remaining: {minute, hour, day}), chats (last 10 with unread count), contacts (count), groups (count), config (output, timeout, risk_accepted, device_id)
- Offline-capable sections: config (reads config.yaml), rate_limit (reads state.json)
- Online sections: daemon, chats, contacts, groups (require daemon RPC)
- Use `runCtx.Formatter` for output formatting

---

### Wave 2: Safety & Privacy (2-3 days)

**Objective:** Make gowa-cli the safest WhatsApp automation tool in existence. Every safety feature is a competitive moat that no competitor has.

**Version bump:** 0.7.0 -> 0.8.0

---

#### Story 2.1: Read-Only Mode

**Priority:** P0
**Effort:** M
**Dependencies:** None
**Acceptance Criteria:**
- [ ] Config key `read_only: true` (env: `GOWA_READ_ONLY`) disables all write operations
- [ ] Cobra annotation `gowa:write` on all commands that modify WhatsApp state (send, group create/leave, logout)
- [ ] `PersistentPreRunE` in root.go checks annotation + config and returns CLIError (exit 2) if write attempted in read-only mode
- [ ] `gowa context` shows `read_only: true/false` in output
- [ ] `--read-only` flag override works per-invocation (higher priority than config)
- [ ] All read commands (chat list, chat messages, contact list, search, group list, group info, device status, context) work normally in read-only mode

**Files to Create/Modify:**
- `cmd/root.go` -- Add read-only check in PersistentPreRunE, add `--read-only` flag
- `cmd/send.go` -- Add `gowa:write` annotation
- `cmd/group.go` -- Add `gowa:write` annotation to create, leave, join subcommands
- `cmd/logout.go` -- Add `gowa:write` annotation
- `internal/config/config.go` -- Add `read_only` config key with env binding

**Technical Notes:**
- Cobra annotations: `cmd.Annotations = map[string]string{"gowa:write": "true"}`
- Check in PersistentPreRunE: `if cfg.GetBool("read_only") && cmd.Annotations["gowa:write"] == "true" { return CLIError... }`
- This is safer than middleware because it catches all subcommands including future ones that forget to register
- Flag `--read-only` uses `cmd.Flags().Bool("read-only", false, "...")` and overrides config via viper binding
- wu-cli calls this "privacy constraints mode: none" -- we make it a first-class feature

---

#### Story 2.2: Privacy Constraints (Per-Chat Access Control)

**Priority:** P0
**Effort:** L
**Dependencies:** Story 2.1
**Acceptance Criteria:**
- [ ] Config section `privacy.constraints` supports per-JID rules: `full`, `read`, `none`
- [ ] Wildcard patterns supported: `*@g.us` (all groups), `*` (default), `5511*` (country prefix)
- [ ] `none` contacts are excluded from `chat list`, `chat messages`, `contact list`, `search` results
- [ ] `read` contacts allow listing and reading but block `send` to them
- [ ] `full` contacts have no restrictions (default for unconfigured JIDs)
- [ ] `gowa privacy list` shows current constraints
- [ ] `gowa privacy set <jid-pattern> <level>` sets a constraint
- [ ] `gowa privacy check <jid>` reports effective access level for a JID
- [ ] Constraints are enforced in daemon RPC layer (not just CLI) so MCP server inherits them

**Files to Create/Modify:**
- `cmd/privacy.go` -- New Cobra command group: privacy list|set|check
- `internal/privacy/constraints.go` -- Constraint engine (match JID to pattern, resolve level)
- `internal/privacy/constraints_test.go` -- Unit tests for pattern matching
- `internal/config/config.go` -- Add privacy.constraints config section
- `internal/daemon/server.go` -- Apply constraints filter to RPC responses
- `internal/service/messenger.go` -- Check constraint before send operations

**Technical Notes:**
- Config format in `~/.config/gowa/config.yaml`:
  ```yaml
  privacy:
    default: full  # full|read|none
    constraints:
      - pattern: "*@g.us"
        level: read
      - pattern: "5511999999999"
        level: none
  ```
- Pattern matching order: most specific first (exact JID > prefix > wildcard group > default)
- Enforcement point is daemon RPC server (server.go) so all clients (CLI, MCP) inherit constraints
- wu-cli proved this is the most-requested safety feature for agent use cases

---

#### Story 2.3: Auto-Presence Simulation

**Priority:** P1
**Effort:** M
**Dependencies:** None
**Acceptance Criteria:**
- [ ] Config key `safety.auto_presence: true` enables human-like presence simulation on send
- [ ] Sequence: set online -> set composing -> delay proportional to message length -> send -> set paused -> random delay (1-3s) -> set offline
- [ ] Typing delay formula: `max(2s, min(len(msg)/50 * 1s, 15s))` (2-15 second range)
- [ ] Presence simulation is skipped when `--dry-run` is active
- [ ] `gowa context` shows auto_presence status
- [ ] Can be disabled per-send with `--no-presence` flag

**Files to Create/Modify:**
- `internal/whatsapp/presence.go` -- Presence simulation logic (SetPresence, typing delay calculation)
- `internal/whatsapp/client.go` -- Integrate presence into send flow
- `internal/config/config.go` -- Add `safety.auto_presence` config key
- `cmd/send.go` -- Add `--no-presence` flag

**Technical Notes:**
- whatsmeow methods: `client.SendPresence(types.PresenceAvailable)`, `client.SendChatPresence(jid, types.ChatPresenceComposing, "")`, `client.SendPresence(types.PresenceUnavailable)`
- Delay calculation keeps message sending feeling natural to WhatsApp's detection systems
- This is a significant anti-ban measure that no competitor implements
- The delay is NOT added to `--dry-run` to keep dry runs fast

---

#### Story 2.4: Per-Recipient Rate Limiting

**Priority:** P1
**Effort:** M
**Dependencies:** None
**Acceptance Criteria:**
- [ ] Rate limiter tracks per-recipient send counts in addition to global limits
- [ ] Default per-recipient limits: 5/hour, 20/day (configurable)
- [ ] New global limit: unique recipients per day (default: 50)
- [ ] `gowa context --rate-limit` shows per-recipient stats for top senders
- [ ] State file (`state.json`) extended with per-recipient tracking
- [ ] Existing global limits (3/min, 30/hr, 200/day) unchanged

**Files to Create/Modify:**
- `internal/safety/ratelimit.go` -- Add per-recipient tracking, unique recipients counter
- `internal/safety/state.go` -- Extend state schema with recipient map
- `internal/safety/ratelimit_test.go` -- Tests for per-recipient limits
- `internal/config/config.go` -- Add rate limit config keys

**Technical Notes:**
- State schema extension:
  ```json
  {
    "sends": [...],
    "recipients": {
      "5511999999999": {"hour": 3, "day": 10, "last": "2026-04-05T10:00:00Z"},
      "5511888888888": {"hour": 1, "day": 5, "last": "2026-04-05T09:30:00Z"}
    },
    "unique_recipients_today": 12
  }
  ```
- Per-recipient check runs AFTER global check (global is cheaper)
- Unique recipients counter resets daily (midnight UTC or configurable timezone)
- Config keys: `safety.rate_limit.per_recipient_hour`, `safety.rate_limit.per_recipient_day`, `safety.rate_limit.unique_recipients_day`

---

#### Story 2.5: Enhanced Audit Log (GDPR/LGPD Compliance)

**Priority:** P1
**Effort:** L
**Dependencies:** None
**Acceptance Criteria:**
- [ ] Audit log entries hash recipient JIDs by default (`sha256(jid + salt)`) instead of storing plaintext
- [ ] Config `audit.hash_recipients: true` (default) / `false` for debug mode
- [ ] `gowa audit export --format jsonl|csv|json` exports audit log
- [ ] `gowa audit purge --before <date>` deletes entries older than date
- [ ] `gowa audit stats` shows send counts by day/hour, top recipients (hashed)
- [ ] Config `audit.retention_days: 90` auto-purges old entries on daemon start
- [ ] Salt is auto-generated on first use and stored in `~/.config/gowa/audit.salt`

**Files to Create/Modify:**
- `cmd/audit.go` -- New Cobra command group: audit export|purge|stats
- `internal/safety/audit.go` -- Add hashing, export, purge, stats functions
- `internal/safety/audit_test.go` -- Tests for hashing, purge, export
- `internal/config/config.go` -- Add audit config section
- `internal/daemon/daemon.go` -- Add retention policy enforcement on startup

**Technical Notes:**
- LGPD (Brazil) and GDPR (EU) require: data minimization, retention limits, right to erasure, audit trail
- Hash function: `sha256(jid + file_salt)` -- deterministic per-install so same JID always maps to same hash (useful for analytics)
- Salt file: `~/.config/gowa/audit.salt` (32 random bytes, hex encoded, created on first audit write)
- Export formats: JSONL (default, one entry per line), CSV (for spreadsheets), JSON (array)
- Purge is destructive: requires `--confirm` flag or interactive confirmation

---

#### Story 2.6: Doctor Command (`gowa doctor`)

**Priority:** P1
**Effort:** M
**Dependencies:** None (core checks work independently; checks for 2.1-2.5 features added incrementally as those stories complete). Execute last in Wave 2.
**Acceptance Criteria:**
- [ ] `gowa doctor` runs a comprehensive health check and reports status of all subsystems
- [ ] Checks: daemon running, session valid, config readable, state file intact, audit log writable, rate limits not exhausted, privacy constraints valid, disk space for DBs
- [ ] Each check reports: PASS, WARN, FAIL with actionable message
- [ ] `--json` outputs structured results for agent consumption
- [ ] `--fix` attempts auto-repair for common issues (stale PID file, corrupt state.json, missing config keys)
- [ ] Exit code 0 if all pass, 1 if any fail

**Files to Create/Modify:**
- `cmd/doctor.go` -- New Cobra command with check runner
- `internal/doctor/checks.go` -- Individual check functions (daemon, session, config, state, audit, disk)
- `internal/doctor/checks_test.go` -- Unit tests for each check

**Technical Notes:**
- Check list:
  1. `config_readable` -- Can parse config.yaml
  2. `daemon_running` -- PID file exists and process alive
  3. `session_valid` -- session.db exists and has device tables
  4. `state_intact` -- state.json parseable, no corruption
  5. `audit_writable` -- Can append to audit.log
  6. `rate_limit_headroom` -- At least 1 send remaining in each window
  7. `privacy_constraints_valid` -- All patterns compile, no conflicts
  8. `disk_space` -- At least 100MB free in config directory
  9. `socket_accessible` -- Unix socket exists and connectable
  10. `whatsmeow_version` -- Report whatsmeow version in go.mod
- `--fix` actions: remove stale PID file, regenerate empty state.json, create missing config.yaml with defaults

---

### Wave 3: Agent Integration (3-4 days)

**Objective:** Make gowa-cli a first-class MCP server and add the message types that agents need most (reactions, edit, delete, voice notes, link previews).

**Version bump:** 0.8.0 -> 0.9.0

---

#### Story 3.1: MCP Server (`gowa mcp`) -- Read Tools

**Priority:** P0
**Effort:** XL
**Dependencies:** Story 2.2 recommended (privacy constraints filter MCP responses) but not blocking — Phase 1 is read-only
**Acceptance Criteria:**
- [ ] `gowa mcp` starts an MCP server (stdio transport) that connects to the running daemon via Unix socket
- [ ] Uses `github.com/mark3labs/mcp-go` library
- [ ] When daemon is not running, exits with clear error: "daemon not running, start with: gowa daemon start"
- [ ] Integration tests verify all 12 read tools via stdio transport mock
- [ ] Phase 1 read tools implemented (12 tools):
  - `list_chats` -- List chats with pagination
  - `get_chat_messages` -- Get messages for a chat
  - `search_messages` -- FTS5 search across all chats
  - `list_contacts` -- List contacts
  - `get_contact` -- Get single contact details
  - `list_groups` -- List groups
  - `get_group_info` -- Get group details (participants, admins, description)
  - `get_device_status` -- Device and connection info
  - `get_rate_limit_status` -- Current rate limit state
  - `get_context` -- Full context dump (same as `gowa context`)
  - `check_number` -- Check if number is on WhatsApp
  - `get_privacy_level` -- Check privacy constraint for a JID
- [ ] 7 MCP resources implemented with `gowa://` URI scheme:
  - `gowa://chats` -- Chat list
  - `gowa://chats/{jid}/messages` -- Messages for chat
  - `gowa://contacts` -- Contact list
  - `gowa://contacts/{jid}` -- Single contact
  - `gowa://groups` -- Group list
  - `gowa://groups/{jid}` -- Group info
  - `gowa://config` -- Current config summary
- [ ] Privacy constraints automatically enforced (inherited from daemon)
- [ ] All tools return structured JSON with consistent schema
- [ ] MCP server advertises capabilities in `gowa.tools.json`

**Files to Create/Modify:**
- `cmd/mcp.go` -- Cobra command that starts MCP server
- `internal/mcp/server.go` -- MCP server setup, tool/resource registration
- `internal/mcp/tools_read.go` -- Read tool implementations
- `internal/mcp/resources.go` -- Resource implementations
- `internal/mcp/schema.go` -- JSON schema definitions for tool inputs/outputs
- `go.mod` -- Add `github.com/mark3labs/mcp-go`
- `gowa.tools.json` -- Update with MCP server info

**Technical Notes:**
- Architecture: MCP server (stdio) -> daemon client (Unix socket JSON-RPC) -> daemon -> WhatsApp
- The MCP server does NOT connect to WhatsApp directly. It reuses the daemon connection.
- This means: privacy constraints, rate limits, audit log all apply automatically
- mcp-go stdio transport reads from stdin, writes to stdout. CLI output goes to stderr.
- Tool naming convention: `gowa_list_chats`, `gowa_search_messages` etc. (namespaced)
- Resource URI scheme: `gowa://` with path matching
- Phase 1 is read-only, so safe to ship even before all Wave 2 stories are done

---

#### Story 3.2: MCP Server -- Write Tools

**Priority:** P0
**Effort:** L
**Dependencies:** Story 3.1; Stories 3.4 and 3.5 for reaction/edit/delete tools (ship send_text/image/file first, add reaction/edit/delete when 3.4+3.5 complete)
**Acceptance Criteria:**
- [ ] Phase 2 write tools implemented (6 tools):
  - `send_text` -- Send text message (with rate limit + presence + privacy check)
  - `send_image` -- Send image with optional caption
  - `send_file` -- Send file with optional caption
  - `send_reaction` -- React to a message (depends on Story 3.4)
  - `edit_message` -- Edit a sent message (depends on Story 3.5)
  - `delete_message` -- Delete/revoke a message (depends on Story 3.5)
- [ ] All write tools respect read-only mode (return error if active)
- [ ] All write tools enforce rate limits and privacy constraints
- [ ] All write tools log to audit trail
- [ ] `--dry-run` equivalent: tool parameter `dry_run: true` validates without sending

**Files to Create/Modify:**
- `internal/mcp/tools_write.go` -- Write tool implementations
- `internal/mcp/server.go` -- Register write tools

**Technical Notes:**
- Write tools map to existing daemon RPC methods (send.text, send.image, send.file)
- New RPC methods needed for: reactions, edit, delete (added in Stories 3.4, 3.5)
- Rate limit check happens in daemon (via `safety.CheckAndRecordSend`), not in MCP server
- dry_run parameter: call daemon with dry_run flag, daemon validates but skips actual send

---

#### Story 3.3: MCP Server -- Group Tools

**Priority:** P1
**Effort:** M
**Dependencies:** Story 3.1
**Acceptance Criteria:**
- [ ] Phase 3 group tools implemented (4 tools):
  - `create_group` -- Create group with participants
  - `leave_group` -- Leave a group
  - `get_invite_link` -- Get group invite link
  - `join_group` -- Join group via invite link
- [ ] Group tools respect read-only mode
- [ ] Group tools respect privacy constraints (if group JID is `none`, block all operations)

**Files to Create/Modify:**
- `internal/mcp/tools_group.go` -- Group tool implementations
- `internal/mcp/server.go` -- Register group tools

**Technical Notes:**
- Maps directly to existing daemon RPC methods (group.create, group.leave, group.invite_link, group.join)
- No new daemon functionality needed; only MCP tool wrappers

---

#### Story 3.4: Message Reactions

**Priority:** P0
**Effort:** M
**Dependencies:** None
**Acceptance Criteria:**
- [ ] `gowa send reaction --to <jid> --message-id <id> <emoji>` sends a reaction
- [ ] `gowa send reaction --to <jid> --message-id <id> --remove` removes a reaction
- [ ] Received reactions stored in message store and visible in `gowa chat messages`
- [ ] Reactions appear in search results when searching for the emoji
- [ ] Daemon RPC method `send.reaction` exposed
- [ ] Rate limiter counts reactions (they count toward WhatsApp's limits)

**Files to Create/Modify:**
- `cmd/send.go` -- Add `reaction` subcommand
- `internal/whatsapp/client.go` -- Add `SendReaction(jid, messageID, emoji)` method
- `internal/daemon/server.go` -- Add `send.reaction` RPC method
- `internal/daemon/daemon.go` -- Handle incoming reaction events
- `internal/msgstore/reactions.go` -- Store/query reactions in SQLite

**Technical Notes:**
- whatsmeow: `client.SendMessage(ctx, jid, &waE2E.Message{ReactionMessage: &waE2E.ReactionMessage{Key: msgKey, Text: &emoji}})`
- Remove reaction: send empty string as emoji
- Event handler: `events.Message` with `msg.Message.ReactionMessage != nil`
- SQLite schema: `reactions(message_id TEXT, sender_jid TEXT, emoji TEXT, timestamp INTEGER, PRIMARY KEY(message_id, sender_jid))`

---

#### Story 3.5: Message Edit & Delete (Revoke)

**Priority:** P1
**Effort:** M
**Dependencies:** None
**Acceptance Criteria:**
- [ ] `gowa send edit --to <jid> --message-id <id> "new text"` edits a sent message
- [ ] `gowa send delete --to <jid> --message-id <id>` revokes a sent message (delete for everyone)
- [ ] Edit/delete only works on own messages (validated client-side)
- [ ] Edit/delete events from others stored in message store
- [ ] Daemon RPC methods `send.edit` and `send.delete` exposed
- [ ] Edited messages show `(edited)` flag in `gowa chat messages` output

**Files to Create/Modify:**
- `cmd/send.go` -- Add `edit` and `delete` subcommands
- `internal/whatsapp/client.go` -- Add `EditMessage()` and `RevokeMessage()` methods
- `internal/daemon/server.go` -- Add `send.edit` and `send.delete` RPC methods
- `internal/daemon/daemon.go` -- Handle incoming edit/revoke events
- `internal/msgstore/` -- Update schema for edit history and revoked flag

**Technical Notes:**
- whatsmeow edit: construct `waE2E.Message` with `EditedMessage` field containing the new text and original message key. Verify exact struct against pinned whatsmeow commit `v0.0.0-20260322133016`.
- whatsmeow revoke: construct `waE2E.Message` with `ProtocolMessage{Key: originalMsgKey, Type: waE2E.ProtocolMessage_REVOKE.Enum()}`. Verify exact API against pinned whatsmeow version.
- **Note:** `BuildEdit`/`BuildRevoke` are helper names from wacli PRs — verify if they exist in our pinned whatsmeow version before using. If not, construct the protobuf manually.
- Edit history: store original text + edit timestamp in separate column or JSON array
- Revoke: set `revoked = 1` flag on message, display as "This message was deleted" in output

---

#### Story 3.6: Voice Notes (PTT) with Waveform

**Priority:** P2
**Effort:** L
**Dependencies:** None
**Acceptance Criteria:**
- [ ] `gowa send voice --to <jid> <audio-file>` sends audio as push-to-talk voice note
- [ ] Supported formats: `.ogg` (native), `.mp3`, `.wav`, `.m4a` (converted to ogg/opus)
- [ ] Waveform data generated from audio file and included in message (WhatsApp displays waveform UI)
- [ ] Duration extracted from audio metadata
- [ ] File size validated (WhatsApp limit: 16MB for audio)
- [ ] Daemon RPC method `send.voice` exposed

**Files to Create/Modify:**
- `cmd/send.go` -- Add `voice` subcommand
- `internal/whatsapp/client.go` -- Add `SendVoiceNote()` method
- `internal/whatsapp/audio.go` -- Audio processing (waveform generation, format detection, duration extraction)
- `internal/daemon/server.go` -- Add `send.voice` RPC method

**Technical Notes:**
- whatsmeow voice note: `AudioMessage` with `Ptt: true`, `Waveform: []byte{...}`, `Seconds: uint32`, `Mimetype: "audio/ogg; codecs=opus"`
- Waveform: 64 bytes, each 0-100, representing amplitude samples across the audio duration
- Pure Go audio processing: use `github.com/hajimehoshi/go-mp3` or similar for duration extraction
- For waveform: sample raw PCM data at 64 evenly spaced points, normalize to 0-100 range
- If input is not ogg/opus, use `exec.Command("ffmpeg", ...)` with fallback error message if ffmpeg not installed
- Add `internal/safety/validate.go` entry: `ValidateAudioFile()` with size + extension checks

---

#### Story 3.7: Link Preview Auto-Generation

**Priority:** P2
**Effort:** M
**Dependencies:** None
**Acceptance Criteria:**
- [ ] When `gowa send text` message contains a URL, link preview metadata is fetched and attached
- [ ] Preview includes: title, description, thumbnail (if available), canonical URL
- [ ] Config `safety.auto_link_preview: true` (default) / `false`
- [ ] `--no-preview` flag disables preview for a single send
- [ ] Preview fetching has 5s timeout, fails gracefully (sends without preview)
- [ ] Preview data cached in SQLite for 24 hours (avoid re-fetching same URLs)

**Files to Create/Modify:**
- `internal/whatsapp/preview.go` -- URL extraction, OGP/meta fetching, thumbnail download
- `internal/whatsapp/client.go` -- Integrate preview into SendText flow
- `internal/msgstore/preview_cache.go` -- SQLite cache for preview data
- `cmd/send.go` -- Add `--no-preview` flag
- `internal/config/config.go` -- Add `safety.auto_link_preview` config key

**Technical Notes:**
- URL detection: regex `https?://[^\s]+` in message text
- Fetch: HTTP GET with 5s timeout, parse `<meta property="og:title">`, `og:description`, `og:image`
- Fallback: `<title>` tag if no OGP
- Thumbnail: download og:image, resize to 300x300 max (WhatsApp requirement)
- whatsmeow: `ExtendedTextMessage` with `Title`, `Description`, `CanonicalUrl`, `JpegThumbnail`
- Cache key: URL hash, expire after 24h

---

#### Story 3.8: NDJSON Lifecycle Events on stderr

**Priority:** P1
**Effort:** M
**Dependencies:** None
**Acceptance Criteria:**
- [ ] `gowa daemon start --events` streams lifecycle events as NDJSON to stderr
- [ ] Event types: `connected`, `disconnected`, `message.received`, `message.sent`, `presence.update`, `group.update`, `qr.scanned`, `logged_out`, `rate_limited`, `error`
- [ ] Each event: `{"type": "...", "timestamp": "...", "data": {...}}`
- [ ] `gowa daemon logs --events` connects to running daemon and tails events
- [ ] Events can be filtered: `--events=message.received,message.sent`
- [ ] Events respect privacy constraints (none-level JIDs are excluded)

**Files to Create/Modify:**
- `internal/daemon/events.go` -- Event type definitions, NDJSON writer, filter logic
- `internal/daemon/daemon.go` -- Emit events from whatsmeow event handlers
- `cmd/daemon.go` -- Add `--events` flag to start and logs subcommands
- `internal/daemon/server.go` -- Add `events.subscribe` RPC method for remote tailing

**Technical Notes:**
- NDJSON = newline-delimited JSON, one JSON object per line on stderr
- stderr is chosen so stdout remains clean for command output
- Events are fire-and-forget (no backpressure, no buffering beyond Go channel)
- Filter: comma-separated event types, matched by prefix (`message.*` matches all message events)
- Privacy filter: run each event through constraint engine before emitting
- This enables agents to subscribe to real-time WhatsApp events for reactive workflows

---

### Wave 4: Feature Parity & Beyond (4-5 days)

**Objective:** Close every remaining gap with wacli + wu-cli + GoWA REST. Add features that none of them have. Reach v1.0.0.

**Version bump:** 0.9.0 -> 1.0.0

---

#### Story 4.1: Multi-Account Support

**Priority:** P1
**Effort:** XL
**Dependencies:** None (but must redesign config/state paths)
**Acceptance Criteria:**
- [ ] `gowa account add` pairs a new WhatsApp account
- [ ] `gowa account list` shows all paired accounts with status
- [ ] `gowa account use <name>` sets the default account
- [ ] `gowa account remove <name>` unpairs and cleans up
- [ ] All commands accept `--account <name>` to target specific account
- [ ] Each account has isolated: session.db, messages.db, state.json, audit.log
- [ ] Daemon manages multiple whatsmeow connections simultaneously
- [ ] Config: `accounts` section in config.yaml with named entries

**Files to Create/Modify:**
- `cmd/account.go` -- New Cobra command group: account add|list|use|remove
- `internal/config/config.go` -- Multi-account config section
- `internal/daemon/daemon.go` -- Multi-connection management
- `internal/daemon/server.go` -- Account-scoped RPC methods
- `internal/daemon/lock.go` -- Per-account PID/socket paths

**Technical Notes:**
- Data directory: `~/.config/gowa/accounts/<name>/` (session.db, messages.db, state.json, audit.log)
- Default account stored in `~/.config/gowa/config.yaml` as `default_account: <name>`
- Daemon runs one goroutine per account, each with its own whatsmeow Client
- RPC methods gain `account` parameter (defaults to `default_account`)
- Migration: on first run with multi-account, move existing files to `accounts/default/`
- GoWA REST v8 proved multi-account is the second most requested feature after MCP

---

#### Story 4.2: Chat State Management (Archive, Pin, Mute)

**Priority:** P1
**Effort:** M
**Dependencies:** None
**Acceptance Criteria:**
- [ ] `gowa chat archive <jid>` / `gowa chat unarchive <jid>` toggles archive state
- [ ] `gowa chat pin <jid>` / `gowa chat unpin <jid>` toggles pin state
- [ ] `gowa chat mute <jid> --duration 8h` / `gowa chat unmute <jid>` toggles mute
- [ ] `gowa chat mark-read <jid>` marks chat as read
- [ ] `gowa chat list` shows archive/pin/mute status columns
- [ ] Daemon RPC methods for each action exposed

**Files to Create/Modify:**
- `cmd/chat.go` -- Add archive, unarchive, pin, unpin, mute, unmute, mark-read subcommands
- `internal/whatsapp/client.go` -- Add chat state methods
- `internal/daemon/server.go` -- Add chat state RPC methods
- `internal/msgstore/` -- Store chat state metadata

**Technical Notes:**
- whatsmeow app state: use `appstate.BuildMute`, `appstate.BuildArchive`, `appstate.BuildPin` mutation builders, then `client.SendAppState()`. Verify exact API against pinned whatsmeow version — app state API varies between versions.
- Mark read: `client.MarkRead([]types.MessageID{lastMsgID}, time.Now(), jid, types.EmptyJID)`
- Mute duration: Go duration parsing, convert to Unix timestamp for whatsmeow
- These are lightweight app state mutations, not messages, so no rate limit impact

---

#### Story 4.3: JID Aliasing System

**Priority:** P2
**Effort:** M
**Dependencies:** None
**Acceptance Criteria:**
- [ ] `gowa alias set <name> <jid>` creates a named alias (e.g., `gowa alias set mom 5511999999999`)
- [ ] `gowa alias list` shows all aliases
- [ ] `gowa alias remove <name>` removes an alias
- [ ] All commands accepting JID also accept alias names (resolved in JID parser)
- [ ] Aliases stored in `~/.config/gowa/config.yaml` under `aliases` section
- [ ] Aliases work with privacy constraints (alias resolves before constraint check)

**Files to Create/Modify:**
- `cmd/alias.go` -- New Cobra command group: alias set|list|remove
- `internal/whatsapp/jid.go` -- Extend `parseJID()` to check aliases first
- `internal/config/config.go` -- Add `aliases` config section

**Technical Notes:**
- Config format:
  ```yaml
  aliases:
    mom: "5511999999999"
    work-group: "120363012345678@g.us"
    team: "5511888888888"
  ```
- Resolution order in `parseJID()`: check aliases map -> check if raw JID -> parse as phone number
- Pattern from eddmann/whatsapp-cli, significantly improves DX for both humans and agents

---

#### Story 4.4: Multi-Format Output (JSONL, CSV, TSV + --fields)

**Priority:** P1
**Effort:** M
**Dependencies:** None
**Acceptance Criteria:**
- [ ] `--output jsonl` outputs one JSON object per line (NDJSON)
- [ ] `--output csv` outputs CSV with header row
- [ ] `--output tsv` outputs TSV with header row
- [ ] `--fields id,name,jid` selects and reorders output columns (works with all formats)
- [ ] Existing formats (table, json, quiet) unchanged
- [ ] `gowa.tools.json` updated to document all output formats

**Files to Create/Modify:**
- `internal/output/jsonl.go` -- JSONL formatter
- `internal/output/csv.go` -- CSV formatter (using `encoding/csv`)
- `internal/output/tsv.go` -- TSV formatter
- `internal/output/formatter.go` -- Register new formats in `New()` factory, add `--fields` support
- `cmd/root.go` -- Extend `--output` flag validation to include new formats
- `gowa.tools.json` -- Document output formats

**Technical Notes:**
- JSONL: iterate over data slice, `json.Marshal` each row, write + newline
- CSV/TSV: first row is headers (from columns or --fields), subsequent rows are values
- `--fields` is a comma-separated string parsed in `FilterFields()` (already exists in `internal/output/formatter.go`, extend to all formatters)
- **Migration note:** Current root.go has `--json` and `--quiet` flags. Add new `--output` flag accepting `table|json|quiet|jsonl|csv|tsv`. Keep `--json` and `--quiet` as aliases for backward compatibility. Precedence: `--json` > `--output` > config.
- This is critical for agent pipelines: `gowa chat list --output jsonl --fields jid,name | jq ...`

---

#### Story 4.5: Chat/Message Export

**Priority:** P1
**Effort:** M
**Dependencies:** Story 4.4 (uses multi-format output)
**Acceptance Criteria:**
- [ ] `gowa chat export <jid> --format jsonl|json|csv|md` exports full chat history
- [ ] `gowa chat export <jid> --since 2026-01-01 --until 2026-04-01` date range filter
- [ ] `gowa chat export-all --format jsonl` exports all chats (respects privacy constraints)
- [ ] Markdown format: human-readable with timestamps, sender names, media placeholders
- [ ] Export includes metadata header (chat JID, participant count, message count, date range)
- [ ] Large exports stream to stdout (no memory accumulation)

**Files to Create/Modify:**
- `cmd/chat.go` -- Add `export` and `export-all` subcommands
- `internal/msgstore/export.go` -- Streaming export with format selection and date filtering

**Technical Notes:**
- Streaming: use `msgstore.QueryMessages()` with cursor/pagination, format each batch, write to stdout
- Markdown format: `[2026-04-05 10:30] **John**: Hello!` per line
- Media placeholders in markdown: `[Image: photo_123.jpg]`, `[Voice Note: 0:15]`
- Privacy constraints enforced: `none` chats skipped in export-all, error for single export
- wu-cli export pipeline was their most innovative feature; we match + add streaming

---

#### Story 4.6: Message Forwarding

**Priority:** P2
**Effort:** S
**Dependencies:** None
**Acceptance Criteria:**
- [ ] `gowa send forward --from <source-jid> --message-id <id> --to <target-jid>` forwards a message
- [ ] Forwarded messages show "Forwarded" indicator (WhatsApp native)
- [ ] Works for all message types (text, image, file, voice)
- [ ] Rate limiter counts forwards as sends

**Files to Create/Modify:**
- `cmd/send.go` -- Add `forward` subcommand
- `internal/whatsapp/client.go` -- Add `ForwardMessage()` method
- `internal/daemon/server.go` -- Add `send.forward` RPC method

**Technical Notes:**
- whatsmeow: fetch original message from store, set `ContextInfo.IsForwarded = true`, send to target
- Forward count: if already forwarded 4+ times, WhatsApp shows "Forwarded many times" (handled by protocol)

---

#### Story 4.7: WhatsApp Business Message Parsing

**Priority:** P2
**Effort:** M
**Dependencies:** None
**Acceptance Criteria:**
- [ ] Incoming WhatsApp Business messages parsed and stored with structured metadata
- [ ] Business message types: template, list, reply button, product, catalog, order
- [ ] `gowa chat messages` displays business messages with type indicator
- [ ] `--json` output includes full business message structure
- [ ] `gowa search` indexes business message text content

**Files to Create/Modify:**
- `internal/msgstore/business.go` -- Business message type parsing and storage
- `internal/daemon/daemon.go` -- Handle business message events
- `internal/output/` -- Business message display formatting

**Technical Notes:**
- whatsmeow provides business message types in `waE2E.Message`: `ListMessage`, `ListResponseMessage`, `TemplateMessage`, `TemplateButtonReplyMessage`, `ProductMessage`, `OrderMessage`
- Store raw proto + parsed structured fields in messages.db
- FTS5 index: extract text from all business message fields for search
- wacli community specifically requested this (#38, #41)

---

#### Story 4.8: WhatsApp Channels/Newsletter Support

**Priority:** P2
**Effort:** M
**Dependencies:** None
**Acceptance Criteria:**
- [ ] `gowa channel list` lists subscribed channels/newsletters
- [ ] `gowa channel messages <jid>` reads channel messages
- [ ] `gowa channel subscribe <invite-link>` subscribes to a channel
- [ ] `gowa channel unsubscribe <jid>` unsubscribes
- [ ] Channel messages stored in message store and searchable via FTS5
- [ ] Daemon RPC methods for channel operations exposed

**Files to Create/Modify:**
- `cmd/channel.go` -- New Cobra command group: channel list|messages|subscribe|unsubscribe
- `internal/whatsapp/client.go` -- Add channel methods
- `internal/daemon/server.go` -- Add channel RPC methods
- `internal/daemon/daemon.go` -- Handle newsletter events

**Technical Notes:**
- whatsmeow newsletter support: `client.GetSubscribedNewsletters()`, `client.FollowNewsletter()`, `client.UnfollowNewsletter()`
- Newsletter JIDs end with `@newsletter`
- Messages come through normal event handler, filtered by JID suffix
- No competitor CLI supports channels -- this is a unique differentiator

---

#### Story 4.9: Media Download

**Priority:** P1
**Effort:** M
**Dependencies:** None
**Acceptance Criteria:**
- [ ] `gowa media download --message-id <id> --output <path>` downloads media from a message
- [ ] `gowa media download --chat <jid> --all --output-dir <dir>` downloads all media from a chat
- [ ] Supported: images, videos, audio, documents, stickers
- [ ] Original filename preserved when available, fallback to `<type>_<id>.<ext>`
- [ ] Progress indicator for large files (only in table mode, suppressed in json/quiet)
- [ ] Media decryption handled automatically (whatsmeow)

**Files to Create/Modify:**
- `cmd/media.go` -- New Cobra command group: media download
- `internal/whatsapp/media.go` -- Media download, decryption, file writing
- `internal/daemon/server.go` -- Add `media.download` RPC method

**Technical Notes:**
- whatsmeow: `client.Download(msg)` handles decryption of any media message
- Media URL expires, so download must happen while message is fresh or re-request from server
- Batch download: iterate messages with media in msgstore, download sequentially with rate limiting
- File naming: use `msg.Info.MediaType` + message ID + detected extension
- Privacy constraints: respect `none` level (block download from restricted chats)

---

#### Story 4.10: History Backfill on Demand

**Priority:** P2
**Effort:** L
**Dependencies:** None
**Acceptance Criteria:**
- [ ] `gowa sync history --days 30` requests history sync from WhatsApp servers
- [ ] `gowa sync history --chat <jid> --count 500` requests specific chat history
- [ ] Progress reporting: message count synced, estimated remaining
- [ ] Backfill is idempotent (duplicate messages detected and skipped)
- [ ] `gowa sync status` shows last sync time, message counts, sync state

**Files to Create/Modify:**
- `cmd/sync.go` -- New Cobra command group: sync history|status
- `internal/whatsapp/client.go` -- Add history request methods
- `internal/daemon/server.go` -- Add `sync.history` and `sync.status` RPC methods
- `internal/msgstore/` -- Deduplication logic for incoming history messages

**Technical Notes:**
- whatsmeow history sync: history is received via `events.HistorySync` handler (already implemented in daemon). On-demand backfill uses `client.RequestHistorySyncOnDemand()` — verify availability in pinned whatsmeow version. Fallback: trigger sync by reconnecting with history handler active.
- **Note:** `RequestHistorySync()` is NOT a standard whatsmeow method. Use `RequestHistorySyncOnDemand()` or the reconnection pattern.
- Deduplication: unique constraint on `(chat_jid, message_id)` in SQLite, INSERT OR IGNORE
- Progress: count events from `events.HistorySync`, report periodically
- wacli's auto-sync on stale data is a good pattern, but we make it explicit (on-demand) for safety

---

## 4. Architecture Decisions

### ADR-1: MCP Server Connects to Daemon, Not Direct WhatsApp

**Decision:** The MCP server (`gowa mcp`) connects to the running daemon via Unix socket JSON-RPC. It does not establish its own WhatsApp connection.

**Rationale:**
- Single WhatsApp connection per account (protocol requirement; multiple connections cause disconnects)
- All safety features (rate limiter, privacy constraints, audit log) are enforced in the daemon layer
- MCP server inherits all safety guarantees without reimplementing them
- Daemon handles reconnection, event buffering, history sync -- MCP server stays stateless
- Architecture matches wu-cli's proven pattern (VPS daemon + remote clients)

**Consequences:**
- Daemon must be running before MCP server starts
- MCP server startup: check daemon socket, fail fast with helpful error if not running
- Latency: one extra hop (MCP -> Unix socket -> daemon -> WhatsApp) adds ~1ms, negligible

### ADR-2: Cobra Annotations for Read-Only Mode, Not Middleware

**Decision:** Write commands are tagged with `Annotations["gowa:write"] = "true"` and checked in `PersistentPreRunE`, rather than using a separate middleware layer.

**Rationale:**
- Cobra's `PersistentPreRunE` already runs before every command (existing pattern in root.go)
- Annotations are declarative and visible in code review
- New commands that forget the annotation default to read-allowed (safe default)
- No runtime registration or initialization required
- Simpler than a middleware chain for a CLI tool

**Consequences:**
- Every new write command must add the annotation (enforced by code review)
- Read-only check runs on every command (negligible cost: one map lookup)

### ADR-3: Config YAML for Privacy Constraints, Not Separate Database

**Decision:** Privacy constraints are stored in `~/.config/gowa/config.yaml` under the `privacy` key, not in a separate SQLite database.

**Rationale:**
- Constraints are small (typically < 20 rules), YAML is human-readable and editable
- Config is already loaded by viper on every invocation (no extra I/O)
- Users can version-control their config (git, dotfiles)
- Agents can modify constraints via `gowa privacy set` (writes to YAML)
- No schema migration needed; YAML is schema-flexible

**Consequences:**
- Pattern matching runs in memory (fast for < 100 rules, acceptable for < 1000)
- No transactional updates (write to temp file + rename, already the viper pattern)

### ADR-4: Pure Go SQLite Matters for Distribution (modernc.org/sqlite)

**Decision:** Use `modernc.org/sqlite` (pure Go) instead of `mattn/go-sqlite3` (CGO).

**Rationale:**
- `CGO_ENABLED=0` allows static binary compilation for all platforms from a single CI runner
- GoReleaser can cross-compile without toolchain complexity (no gcc for each target)
- Homebrew formula works without Xcode Command Line Tools
- Container images can use `scratch` or `alpine` base (no libc dependency)
- Performance difference is negligible for CLI workloads (not a database server)

**Consequences:**
- Already in use since v0.1.0 (go.mod: `modernc.org/sqlite v1.47.0`)
- Some advanced SQLite features may lag behind CGO version (not blocking for our use cases)
- Binary size is ~2MB larger than CGO equivalent (acceptable tradeoff)

### ADR-5: NDJSON Events on stderr, Not Webhooks or Separate Socket

**Decision:** Lifecycle events (message received, connection status, etc.) are emitted as NDJSON on stderr, not via webhooks or a separate event socket.

**Rationale:**
- stderr is the Unix standard for diagnostic/event output; stdout stays clean for command data
- No additional network configuration needed (no webhook URLs, no ports to expose)
- Piping to `jq`, `grep`, or log files works natively
- AI agents can read stderr for real-time events while parsing stdout for command results
- Simpler than webhooks for CLI use cases; webhooks are a server concern (GoWA REST territory)

**Consequences:**
- Events are fire-and-forget (no guaranteed delivery, no retry)
- Consumers must handle partial JSON lines (e.g., process killed mid-write)
- Not suitable for high-reliability event processing (use audit log for that)

---

## 5. Success Metrics

### Primary Metrics (measured weekly)

| Metric | Target (30 days) | Target (90 days) | Measurement |
|--------|-------------------|-------------------|-------------|
| GitHub stars | 100 | 500 | GitHub API |
| Homebrew installs/week | 20 | 100 | Homebrew analytics |
| MCP tool invocations/day | -- | 50 | `gowa audit stats` (MCP calls logged in audit trail) |
| awesome-agent-skills PR merged | -- | Yes | GitHub PR status |

### Secondary Metrics

| Metric | Target | Measurement |
|--------|--------|-------------|
| awesome-agent-skills listing | Listed within 2 weeks of SKILL.md | PR merged |
| Homebrew tap formula | Published within 1 day of v0.7.0 | `brew info gowa` |
| Zero CGO issues | 0 CGO-related bug reports | GitHub Issues |
| Safety incidents (user bans) | 0 reported | GitHub Issues |
| Time to first message (new user) | < 3 minutes | User feedback |

### Wave-Level Milestones

| Wave | Version | Stories | Done When |
|------|---------|---------|-----------|
| Wave 1 | 0.7.0 | 5 stories | CI green, Homebrew installable, SKILL.md submitted |
| Wave 2 | 0.8.0 | 6 stories | Doctor passes all checks, read-only mode works, privacy constraints enforced |
| Wave 3 | 0.9.0 | 8 stories | MCP server with 22 tools functional, reactions + edit/delete work |
| Wave 4 | 1.0.0 | 10 stories (7+ required) | Multi-account, export, channels, media download all work |

---

## 6. Risks & Mitigations

| # | Risk | Likelihood | Impact | Mitigation |
|---|------|------------|--------|------------|
| R1 | whatsmeow breaking changes | Medium | High | Pin to specific commit in go.mod (already done: `v0.0.0-20260322`), test on update |
| R2 | WhatsApp protocol changes break functionality | Medium | High | whatsmeow community detects changes within 24-48h; we follow upstream |
| R3 | MCP specification changes (breaking) | Low | Medium | mcp-go library abstracts protocol; pin version, update on stable releases |
| R4 | wacli revives with new maintainer | Low | Medium | Our daemon architecture + safety layer is a structural moat they can't replicate quickly |
| R5 | WhatsApp legal action against CLI tools | Low | Critical | Safety-first positioning reduces risk profile; MIT license with prominent disclaimer; no stored credentials or key export; comply promptly with any takedown request |
| R6 | Account ban from testing | Medium | Low | Use dedicated test numbers, `--dry-run` for CI, rate limits on by default |
| R7 | awesome-agent-skills submission rejected | Low | Low | Follow spec exactly, provide working install script, have real users first |
| R8 | Multi-account complexity delays v1.0 | Medium | Medium | Multi-account is Wave 4; v1.0 can ship with single-account if needed (re-scope to v1.1) |
| R9 | Audio processing (voice notes) needs ffmpeg | Medium | Low | Make ffmpeg optional; ogg/opus works natively, other formats show helpful error |
| R10 | Privacy constraint bypasses via direct daemon socket access | Low | Medium | Socket is user-readable only (0600 permissions, already enforced); constraints in daemon, not CLI |
| R11 | MCP protocol loses agent ecosystem momentum | Low | Medium | CLI tools remain functional without MCP; gowa.tools.json and SKILL.md provide fallback discovery; MCP is additive, not required |
| R12 | wu-cli features underestimated; stronger than expected competitor | Medium | Low | wu-cli has 7 stars and solo maintainer; our daemon + safety layer is structural moat; monitor for growth |

---

## 7. Appendix: Competitive Feature Matrix

Complete feature comparison across all analyzed competitors. Green cells (Y) = implemented, red cells (N) = not implemented, yellow cells (P) = partial.

| Feature | gowa-cli 0.6 | gowa-cli 1.0 (planned) | wacli (711*) | wu-cli (7*) | eddmann-cli (7*) | GoWA REST (3.7K*) | whatsapp-mcp (5.4K*) |
|---------|:---:|:---:|:---:|:---:|:---:|:---:|:---:|
| **Architecture** | | | | | | | |
| Daemon (persistent connection) | Y | Y | N | Y (VPS) | N | Y (server) | N (MCP direct) |
| CLI binary | Y | Y | Y | N (npm) | Y | N (server) | N |
| MCP server | N | Y | N | Y (27 tools) | N | Y | Y (native) |
| Multi-account | N | Y | N | N | N | Y (v8) | N |
| **Safety** | | | | | | | |
| Rate limiter | Y | Y | N | N | N | N | N |
| Circuit breaker | Y | Y | N | N | N | N | N |
| Read-only mode | N | Y | N | N | N | N | N |
| Privacy constraints (per-chat) | N | Y | N | Y | N | N | N |
| Auto-presence simulation | N | Y | N | N | N | N | N |
| Per-recipient rate limits | N | Y | N | N | N | N | N |
| Risk acknowledgment gate | Y | Y | N | N | N | N | N |
| Input validation (E.164) | Y | Y | N | N | N | P | N |
| Audit log | Y | Y | N | N | N | N | N |
| GDPR/LGPD audit compliance | N | Y | N | N | N | N | N |
| **Messaging** | | | | | | | |
| Send text | Y | Y | Y | Y | Y | Y | Y |
| Send image | Y | Y | Y | Y | Y | Y | Y |
| Send file/document | Y | Y | Y | Y | Y | Y | Y |
| Send voice note (PTT) | N | Y | N | N | N | Y | N |
| Send reaction | N | Y | P (display) | Y | Y | Y | Y |
| Edit message | N | Y | N | Y | N | Y | N |
| Delete/revoke message | N | Y | N | Y | N | Y | N |
| Forward message | N | Y | N | N | Y | N | N |
| Link preview | N | Y | N | N | N | Y | N |
| Batch send | Y | Y | N | N | N | P | N |
| Send location | N | N | N | Y | N | Y | N |
| Send contact card | N | N | N | Y | N | Y | N |
| Send poll | N | N | N | Y | N | Y | N |
| Send sticker | N | N | N | N | N | Y | N |
| **Search & History** | | | | | | | |
| FTS5 message search | Y | Y | Y | Y (FTS5 ranked) | N | N | N |
| Chat history | Y | Y | Y | Y | Y | N | N |
| History backfill | N | Y | Y (auto) | Y | P (auto-sync) | N | N |
| Chat/message export | N | Y | N | Y (4 formats) | N | N | N |
| **Group Management** | | | | | | | |
| List groups | Y | Y | Y | Y | Y | Y | Y |
| Group info | Y | Y | P | Y | Y | Y | P |
| Create group | Y | Y | N | Y | N | Y | N |
| Leave group | Y | Y | N | Y | N | Y | N |
| Invite link | Y | Y | N | Y | N | Y | N |
| Join via link | Y | Y | N | Y | N | Y | N |
| **Chat Management** | | | | | | | |
| Archive/unarchive | N | Y | N | N | N | Y | N |
| Pin/unpin | N | Y | N | N | N | Y | N |
| Mute/unmute | N | Y | N | N | N | Y | N |
| Mark read | N | Y | N | Y | N | Y | N |
| **Channels/Newsletters** | N | Y | N | N | N | Y | N |
| **Output & DX** | | | | | | | |
| JSON output | Y | Y | Y | Y | Y | Y (API) | Y |
| Table output | Y | Y | P | N | Y | N | N |
| Quiet/bare output | Y | Y | N | N | N | N | N |
| JSONL output | N | Y | N | Y | Y | N | N |
| CSV/TSV output | N | Y | N | Y | Y | N | N |
| --fields column selection | N | Y | N | N | Y | N | N |
| Semantic exit codes | Y | Y | N | N | N | N | N |
| **Agent Integration** | | | | | | | |
| gowa.tools.json manifest | Y | Y | N | N | N | N | N |
| SKILL.md | N | Y | N | N | Y | N | N |
| install-skill.sh (7 agents) | N | Y | N | N | Y | N | N |
| Context command (state dump) | N | Y | N | N | Y | N | N |
| MCP resources (gowa://) | N | Y | N | Y | N | Y | N |
| NDJSON events (stderr) | N | Y | N | N | N | Y (webhooks) | N |
| **Distribution** | | | | | | | |
| Homebrew tap | N | Y | Y | N | N | N | N |
| GoReleaser | N | Y | Y | N | N | Y | N |
| Pure Go (no CGO) | Y | Y | N | N | N | P | N |
| Doctor command | N | Y | N | N | N | N | N |
| JID aliasing | N | Y | N | N | Y | N | N |
| **Business Messages** | N | Y | N | N | N | Y | N |
| **Media Download** | N | Y | N | Y | N | Y | N |

### Legend

- **Y** = Fully implemented
- **P** = Partially implemented
- **N** = Not implemented
- Stars (*) as of 2026-04-05

### Key Differentiators at v1.0

1. **Only CLI with daemon + MCP + safety trifecta** -- no competitor combines all three
2. **Only CLI with privacy constraints** -- per-chat access control for agent safety
3. **Only CLI with auto-presence** -- human-like sending behavior to prevent bans
4. **Only CLI with GDPR/LGPD audit** -- hashed recipients, retention policy, export/purge
5. **Only CLI installable by 7 AI agents** -- SKILL.md + install-skill.sh
6. **Only Go CLI with pure CGO-free builds** -- cross-platform without toolchain complexity
7. **Only CLI with WhatsApp Channels support** -- no competitor CLI reads newsletters

---

> **Execution Note:** All stories are designed for AIOS SDC YOLO mode execution. Each story is self-contained with clear acceptance criteria, file paths, and technical notes. QA reviews should verify: safety invariants preserved, existing tests pass, new functionality has tests, output formats consistent, exit codes correct, privacy constraints enforced where applicable.

---

## 8. References

| Document | Location | Purpose |
|----------|----------|---------|
| Architecture Map | `docs/architecture-map.md` | Current system overview, RPC registry, data flows |
| Phase 3 PRD | `docs/prd/phase3/` | Original daemon + whatsmeow design decisions |
| Connection Flow | `docs/whatsmeow-connection-flow.md` | WhatsApp protocol deep-dive |
| Best Practices | `docs/BEST-PRACTICES.md` | Agent and scripting patterns |
| CLAUDE.md | `.claude/CLAUDE.md` | Developer instructions for AI-assisted development |
| gowa.tools.json | `gowa.tools.json` | Machine-readable command manifest (31 KB) |
| CHANGELOG | `CHANGELOG.md` | Release history v0.1.0 through v0.6.0 |

### Competitor Repos (verified 2026-04-05)

| Repo | Stars | Status |
|------|-------|--------|
| steipete/wacli | 711 | Reduced activity since Feb 2026, 30 open PRs |
| ibrahimhajjaj/wu-cli | 7 | Active, 27 MCP tools, strong feature set |
| eddmann/whatsapp-cli | 7 | Stalled since Jan 2026, excellent SKILL.md pattern |
| aldinokemal/go-whatsapp-web-multidevice | 3,729 | Active, MCP + multi-account (v8) |
| lharries/whatsapp-mcp | 5,487 | Active, validates MCP demand |
| mark3labs/mcp-go | 3,183 | Active, Go MCP SDK choice |
