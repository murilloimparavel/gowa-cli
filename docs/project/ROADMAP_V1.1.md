# GOWA CLI — v1.1.0 Elite Roadmap (Enterprise Agentic Platform)

This roadmap consolidates the strategic analysis of 5 specialized agents (Security, SRE, AI-Integration, Performance, and UX) to transform `gowa-cli` into a world-class AI agent host.

---

## 🥇 PHASE 1: Extreme Resilience & Performance (The Foundation)

### **Anti-Zombie State Machine (SRE)**
- **[ ] Internal Monitor:** Implement states: `ONLINE`, `OSCILLATING` (degraded latency), `ZOMBIE_DETECTED` (ping fail).
- **[ ] Proactive Recovery:** Forced `ResetConnection(true)` after 3 consecutive keep-alive fails (~60s).
- **[ ] SQLite Hardening:** Inject PRAGMAs: `WAL`, `synchronous=NORMAL`, `mmap_size=256MB`, `busy_timeout=5000`.

### **Performance I/O (Go-Guru)**
- **[ ] Context-Aware Commands:** Use `os/exec.CommandContext` for all external calls (ffmpeg, AI agents) to ensure cascading cancellations.
- **[ ] Memory Optimization:** Transition from `[]byte` buffers to `io.Pipe` streaming for large message payloads and media.

---

## 🥈 PHASE 2: Active Notifications & Agentic Integration (The Brain)

### **Webhooks (High Priority)**
- **[ ] Reliable Delivery:** Internal Worker Pool with Buffered Channels for non-blocking webhook dispatch.
- **[ ] HMAC Security:** Signature header `X-Gowa-Signature` (SHA256) with timestamp protection.
- **[ ] Custom Templates:** Support for Handlebars-style templates in `~/.config/gowa/templates/` for flexible JSON payloads.
- **[ ] CLI Tooling:** `gowa notify webhook [add|list|remove]`.

### **Process Spawner & Sandboxing (SecOps)**
- **[ ] Spawner Engine:** Subcommand `gowa notify set-spawner <cmd>`.
- **[ ] Sandbox Isolation:** Integrated support for `bwrap` (Bubblewrap) to isolate AI agents from the host filesystem/network.
- **[ ] Flag Injection Protection:** Validation middleware to prevent command parameter abuse from incoming WhatsApp text.

### **AI Integration (AX)**
- **[ ] Official CLI Support:** Native integration with `claude --print` and `gemini --prompt`.
- **[ ] Context Management:** Auto-injection of `<whatsapp_context>` (last 15 messages) into the agent's prompt.

---

## 🥉 PHASE 3: Advanced UX & Media (The Workflow)

### **Web Pairing UI (UX Enhancement)**
- **[ ] Efemeral HTTP Server:** Implement `gowa pair --web` to spin up a temporary localhost server serving an HTML pairing page.
- **[ ] Auto-Open Browser:** Integration with OS-native commands to open the browser automatically on start.
- **[ ] Real-time Refresh:** Ensure the web page updates immediately when `whatsmeow` generates a new QR code.

### **Observability**
- **[ ] Trace Logs:** Unified log format: `RECV | FILTER | TEMPLATE | DISPATCH`.
- **[ ] Notify Logs:** `gowa notify logs --follow`.
