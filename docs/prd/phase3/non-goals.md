# Non-Goals (Phase 3 does NOT include)

These are explicitly out of scope for this phase:

- **Media downloading/storage** - messages.media_path will remain empty; media content is not downloaded
- **Group management commands** - No create/join/leave/invite group commands
- **Status/stories** - No viewing or posting WhatsApp status updates
- **Voice/video calls** - Not supported by whatsmeow
- **End-to-end encrypted backup** - No backup/restore of message database
- **Multi-account support** - Single WhatsApp account per gowa installation
- **Web UI for QR** - QR only in terminal or PNG file, no web server
- **Message reactions/polls** - Not in scope for this phase
- **Contact sync from phone** - Contacts populated from incoming messages and history sync only
- **Windows support for Unix sockets** - Documented non-goal; Unix/macOS only in v1
- **FTS5 full-text search** - Deferred to Phase 3.1, use LIKE queries in v1
- **Auto-start daemon from CLI commands** - Deferred to Phase 3.1, manual `gowa daemon start` in v1
- **HTTP health endpoint for external monitoring** - Consider for Phase 3.1
- **Encryption at rest for messages.db** - Consider for Phase 3.1; session.db encryption is P0
