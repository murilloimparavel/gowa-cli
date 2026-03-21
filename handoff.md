# Handoff — GOWA CLI Phase 3

## Estado Atual
- **Ultima Story:** US-P3-008 - Safety - Anti-Ban Measures
- **Status:** ALL 6 STORIES COMPLETE
- **Branch:** feat/phase3-embedded-whatsapp

## Phase 3 Summary
All 6 user stories implemented and QA approved:
- US-P3-001: WhatsApp Client Wrapper (whatsmeow + modernc/sqlite)
- US-P3-002: Message Store (SQLite with COALESCE upserts, FTS5)
- US-P3-003: QR Pairing + Phone Pairing (terminal QR, phone codes)
- US-P3-004: Daemon Process Management (Unix socket JSON-RPC, flock, idle timeout)
- US-P3-006: Dual Mode Send (Messenger interface, daemon + REST modes)
- US-P3-008: Anti-Ban Measures (circuit breaker, backoff, typing indicators)

## Key Architecture Decisions
- **Dual DB:** session.db (whatsmeow sqlstore) + messages.db (app msgstore) — never mixed
- **Pure Go SQLite:** modernc.org/sqlite — zero CGO, cross-compilation
- **Unix socket IPC:** JSON-RPC 2.0 with token auth for daemon ↔ CLI communication
- **Messenger interface:** DaemonMessenger (socket) and RESTMessenger (HTTP) — auto-detected
- **Safety layer:** Circuit breaker (5 failures → 30min cooldown), exponential backoff with jitter, typing indicators

## Key Learnings
1. modernc.org/sqlite registers as "sqlite" driver, pragmas must be set via Exec (not DSN)
2. whatsmeow `GetFirstDevice()` and `Logout()` require context.Context
3. `SendPresence` (global) vs `SendChatPresence` (per-chat) are distinct APIs
4. Go `os/exec` for daemon spawn (not fork) — goroutines prevent safe forking
5. COALESCE(NULLIF(excluded.x, ''), table.x) pattern for incremental upserts
