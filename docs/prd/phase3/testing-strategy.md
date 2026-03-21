# Testing Strategy

## Unit Tests

| Package | Test File | What to Test |
|---------|-----------|-------------|
| `internal/msgstore/` | `store_test.go` | CRUD operations, FTS5 search, FTS5 fallback, concurrent access, migrations |
| `internal/daemon/` | `client_test.go` | JSON-RPC serialization/deserialization, socket client |
| `internal/daemon/` | `lock_test.go` | File lock acquisition, stale PID detection |
| `internal/whatsapp/` | `client_test.go` | JID parsing, SendResult conversion (no live WhatsApp) |
| `cmd/` | `send_test.go` | Messenger interface mock, mode selection |

## Integration Tests (manual, with real WhatsApp)

| Test | Steps | Expected |
|------|-------|----------|
| Pair via QR | `gowa pair` | QR displays, scan works, session saved |
| Daemon lifecycle | `start → status → stop → status` | Running → stopped |
| Auto-start | `gowa send text` (no daemon) | Daemon starts, message sent |
| Batch send | `gowa send text --to-file list.txt "msg"` | Random delays between messages |
| Chat query | `gowa chat list --unread` | Shows chats with unread count |
| Backward compat | `gowa send text --api-url http://gowa:3000 --to X "msg"` | Uses REST API |
