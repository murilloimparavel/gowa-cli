# Risk Assessment

| Risk | Probability | Impact | Mitigation |
|------|------------|--------|------------|
| WhatsApp account ban | **HIGH** | HIGH | Anti-ban measures (US-P3-008), rate limiter, typing indicators. **Note:** Risk is identical to Phase 2 — Evolution API also uses whatsmeow internally. Phase 3 does not increase ban risk. See `whatsapp-ban-risk-guide.md` for detailed analysis. Evidence: whatsmeow issue #810, Baileys issue #1869 (March 2026). |
| whatsmeow breaking changes | MEDIUM | MEDIUM | Pin to specific commit hash, test upgrades in isolation. whatsmeow uses pseudo-versions, not semver. |
| WhatsApp protocol changes | LOW | HIGH | whatsmeow maintainer (tulir) tracks protocol changes actively. Mautrix/Matrix ecosystem depends on it. |
| Session expiry during idle | MEDIUM | LOW | Daemon keeps persistent connection. Sessions last 7-20 days without activity. Auto-reconnect handles transient drops. |
| Binary size increase | LOW | LOW | Estimated 35-45MB raw (whatsmeow + protobuf + modernc.org/sqlite). 20-25MB stripped, 15-18MB with UPX. Acceptable for CLI distribution. |
| Single-maintainer risk (tulir) | LOW | HIGH | whatsmeow is used by the entire Mautrix/Matrix bridge ecosystem. Community incentive to maintain. 5,600+ stars, 290+ importers. |
| Platform risk (WhatsApp blocks all unofficial clients) | LOW | CRITICAL | **No true Plan B exists.** Both Phase 2 (GOWA server) and Phase 3 (embedded) depend on whatsmeow. Only escape: official WhatsApp Business Cloud API (paid, requires Meta business registration). Document as accepted risk. |

## Security Considerations (NEW)

**Session data protection:**
- `session.db` contains WhatsApp device keys and encryption tokens in plaintext SQLite
- File permissions: `0600` (owner-only read/write) — REQUIRED
- **P0 recommendation:** Consider SQLCipher or application-level AES-256 encryption for session.db
- If disk is compromised without encryption at rest, attacker gains full WhatsApp account access

**Unix socket security:**
- Socket file permissions: `0600` — only the owning user can connect
- **P0 recommendation:** Add shared-secret authentication: daemon writes random token to `~/.config/gowa/daemon.token` (0600), CLI sends token as first JSON-RPC field. This prevents other same-user processes from controlling WhatsApp
- Alternative: use `SO_PEERCRED` to verify connecting process UID/PID (Linux only)

**Daemon input validation:**
- **CRITICAL:** The daemon server MUST re-validate ALL inputs independently of the CLI
- Phone numbers, file paths, message lengths must be validated using `internal/safety/` package
- Never trust the socket client — treat it as an untrusted boundary

**Data retention:**
- `messages.db` grows indefinitely with no cleanup
- Recommendation: configurable `message_retention_days` (default: 90)
- Auto-delete messages older than threshold via periodic cleanup
- Future: `gowa data purge` command for manual cleanup

**Log content policy:**
- NEVER log message text content or cryptographic keys in `daemon.log`
- Log: operation types, JIDs, error codes, latencies, connection events
- Audit log (`audit.log`) already handles send operation recording
