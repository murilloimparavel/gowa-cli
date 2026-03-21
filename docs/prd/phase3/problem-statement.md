# Problem Statement

The current Phase 2 architecture has significant operational overhead:

1. **External dependency:** Requires the GOWA REST API server running 24/7 in Docker (`docker run codein/go-whatsapp-web-multidevice`)
2. **Resource waste:** Server consumes ~50-100MB RAM even when idle, plus Docker overhead
3. **Infrastructure burden:** Agent code must ensure Docker is running, GOWA container is up, and port 3000 is accessible
4. **Fragile API contract:** The CLI depends on an external project's HTTP API stability (undocumented, community-maintained)
5. **Latency:** Every CLI command requires an HTTP round-trip to localhost, adding ~5-20ms per operation
6. **The CLI is NOT passive:** Agent code only sends messages and periodically checks history. There are no webhooks, no real-time event listeners. This means a full 24/7 server is overkill.

## Current Architecture (Phase 2)

```
Agent Code (Claude Code / script)
    |
    v
gowa-cli (Go binary)
    |  HTTP requests (basic auth)
    v
GOWA REST API Server (Docker, port 3000, 24/7)
    |  whatsmeow internally
    v
WhatsApp Servers
```

## Target Architecture (Phase 3)

```
Agent Code (Claude Code / script)
    |
    v
gowa-cli (Go binary)
    |  Unix socket (JSON-RPC 2.0)
    v
gowa daemon (auto-managed background process)
    |  whatsmeow (embedded)
    |  SQLite (messages, chats, contacts, session)
    v
WhatsApp Servers
```

## Prior Art & Validation

This architecture is validated by multiple production projects:

- **vicentereig/whatsapp-cli** (107 stars) — Nearly identical approach: Go + whatsmeow + SQLite + CLI + JSON output for AI agents. Validates the entire embedded whatsmeow pattern. Does NOT have a daemon (gowa-cli's differentiator).
- **GoClaw** (sausheong/goclaw) — AI agent gateway using whatsmeow + SQLite. Validates single-binary + whatsmeow pattern.
- **gopls** (golang.org/x/tools) — Uses the exact daemon + Unix socket + auto-start + idle shutdown pattern proposed here. Reference implementation for daemon architecture.
- **Evolution API** — Production-grade Go server using whatsmeow at scale. Validates whatsmeow for high-volume messaging.

## Key Lessons from Prior Art

1. **Consumer-defined interfaces** (from whatsapp-cli) — Define `WhatsAppClient` and `MessageStore` interfaces at the consumer level, not the provider. Enables clean mock testing.
2. **Composite PK for messages** — WhatsApp message IDs are only unique within a chat. Must use `PRIMARY KEY (id, chat_jid)`, not `id TEXT PRIMARY KEY`.
3. **UPSERT with COALESCE** — Message metadata arrives incrementally (history sync partial, real-time fills gaps). Use COALESCE in UPSERT to preserve non-empty values.
4. **whatsmeow version pinning is critical** — WebSocket auth failures resolved by version bumps. Pin to known-good commit hash.
5. **Daemon spawn via os/exec** — Go does not support safe fork(). Use `exec.Command(os.Args[0], "daemon", "start", "--foreground")` with `SysProcAttr{Setsid: true}`.
