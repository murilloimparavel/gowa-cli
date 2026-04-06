# GOWA CLI — v1.1.0 Roadmap (Agent-Native Integration)

This roadmap outlines the path from our stable v1.0.0 foundation to an Enterprise-grade Agentic Platform. 

The focus is shifted from basic WhatsApp operations to extreme daemon resilience and native integration with AI CLI agents (like Claude Code and Gemini).

---

## 🥇 PRIORITY 1: Daemon Resilience (Anti-Zombie)

The `gowa` daemon must become absolutely bulletproof against network oscillations and "half-open" TCP states (Zombie connections) before introducing heavy workloads like process spawning.

### Epics:
- **[ ] Proactive State Machine:** Implement an internal state monitor (`ONLINE`, `OSCILLATING`, `RECONNECT_FORCED`).
- **[ ] KeepAlive Timeout Handling:** Listen for `events.KeepAliveTimeout` from `whatsmeow`. Instead of waiting for the default 3-minute hard crash, proactively pause the message send queue (to prevent duplicates).
- **[ ] Aggressive Reset:** If 3 consecutive keep-alive failures occur (~1 minute of silence), force `ResetConnection(true)` to kill the zombie socket and restart the handshake gracefully.
- **[ ] SQLStore Hardening:** Ensure the DSN connection string explicitly uses `_busy_timeout=5000` and `_synchronous=NORMAL` to prevent `database is locked` panics during heavy concurrent read/writes.

---

## 🥈 PRIORITY 2: Active Webhooks & Process Spawning

Transform `gowa` from a passive CLI into an active trigger for AI agents. The daemon will not only listen for messages but actively dispatch them to webhooks or spawn local CLI processes (e.g., Claude Code).

### Epics:
- **[ ] `gowa notify set-webhook <url>`:** 
  - Implement an internal HTTP client in the daemon.
  - Dispatch a structured JSON payload (`wamid`, `jid`, `message.content`, `timestamp`) on every incoming message.
  - Implement **HMAC-SHA256 signature** in headers for secure authentication.
- **[ ] `gowa notify set-spawner <command>`:**
  - Allow configuring a local CLI command to be executed per message (e.g., `claude --print "{{message.content}}"`).
  - **Crucial Security:** Prevent Command Injection. Never use `bash -c`. Always use `os/exec` with strict argument separation.
- **[ ] Bounded Worker Pool:**
  - Implement a queue system (channel buffer) in the daemon.
  - Limit concurrent process spawns (e.g., max 2 instances of `claude` running at the same time) to prevent CPU/RAM exhaustion (OOM crashes).
- **[ ] Interactive TTY Bypass:**
  - Document and configure the execution to handle the lack of a real TTY. Capture `Stdout` and `Stderr` cleanly to return the AI's response via WhatsApp.

---

## 🥉 BACKLOG: Advanced Media Storage

Once the integration layer is stable, optimize memory consumption for media handling.

### Epics:
- **[ ] Pluggable Storage Interface:** Create `internal/storage` with `Put`, `Get`, `Delete` methods.
- **[ ] Local & S3 Drivers:** Implement the default local driver and a cloud driver using `minio-go` (lightweight SDK).
- **[ ] Streaming Uploads:** Transition WhatsApp uploads to use `whatsmeow.UploadReader` with `tempFile=nil`, streaming directly from disk/S3 instead of buffering large `[]byte` arrays in the daemon's RAM.