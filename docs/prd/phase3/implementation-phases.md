# Implementation Phases

## Phase A: Foundation (sequential, ~4-6 hours)

Execute in order (each step depends on the previous):

| Step | Story | Task | Description |
|------|-------|------|-------------|
| A1 | US-P3-001 | Add dependencies | `go get go.mau.fi/whatsmeow modernc.org/sqlite github.com/mdp/qrterminal/v3 github.com/skip2/go-qrcode` |
| A2 | US-P3-001 | Create `internal/whatsapp/` | client.go, session.go - NewWaClient, Connect, Disconnect, Send* |
| A3 | US-P3-002 | Create `internal/msgstore/` | store.go, schema.sql, messages.go, chats.go, contacts.go |
| A4 | US-P3-001 | Create `internal/whatsapp/events.go` | Event handler wiring message events to msgstore |
| A5 | US-P3-003 | Create `internal/whatsapp/qr.go` | QR terminal display, PNG export, PairPhone |
| A6 | US-P3-003 | Create `cmd/pair.go` | gowa pair command with QR + phone pairing |
| A7 | - | Manual test | `gowa pair` + on-demand send via direct whatsmeow |

**Milestone A:** Can pair WhatsApp and send a message directly via whatsmeow (no daemon yet).

## Phase B: Daemon (sequential, ~4-5 hours)

| Step | Story | Task | Description |
|------|-------|------|-------------|
| B1 | US-P3-004 | Create `internal/daemon/lock.go` | Single-instance file lock |
| B2 | US-P3-004 | Create `internal/daemon/server.go` | Unix socket JSON-RPC 2.0 server |
| B3 | US-P3-004 | Create `internal/daemon/client.go` | Unix socket client |
| B4 | US-P3-004 | Create `internal/daemon/daemon.go` | Start/Stop/Status/IsRunning |
| B5 | US-P3-004 | Create `cmd/daemon.go` | gowa daemon start/stop/status/logs |
| B6 | US-P3-004 | Wire event handler to msgstore | Daemon saves incoming messages |
| B7 | - | Manual test | `gowa daemon start` + send via socket + query chat |

**Milestone B:** Daemon starts, connects to WhatsApp, receives messages, responds to CLI via socket.

## Phase C: Integration (can parallelize some tasks, ~3-4 hours)

> **Note:** US-P3-005 and US-P3-007 deferred to Phase 3.1

| Step | Story | Task | Description |
|------|-------|------|-------------|
| C1 | US-P3-005 | Modify `cmd/root.go` | Mode selection, --direct flag, RunContext changes |
| C2 | US-P3-006 | Create Messenger interface | DaemonMessenger, DirectMessenger, RESTMessenger |
| C3 | US-P3-006 | Modify `cmd/send.go` | Use Messenger interface, randomized batch delays |
| C4 | US-P3-007 | Modify `cmd/chat.go` | ChatQuerier interface, new subcommands (read, search) |
| C5 | US-P3-007 | Modify `cmd/device.go` | Dual-mode device status |
| C6 | US-P3-008 | Anti-ban measures | Typing indicators, backoff, circuit breaker |
| C7 | US-P3-008 | Modify `internal/config/config.go` | New config keys with defaults |
| C8 | - | Tests | Unit tests for msgstore, daemon client, Messenger implementations |
| C9 | - | Update docs | Update CLI help text, CLAUDE.md, API-REFERENCE.md |

**Milestone C:** All three modes work transparently. Full backward compatibility with REST API.

**MVP Scope (v1):** 6 stories — US-P3-001, 002, 003, 004, 006, 008
**Deferred (Phase 3.1):** US-P3-005 (auto-start), US-P3-007 (chat enhancements, FTS5)
**Total estimated effort:** 14-18 hours
