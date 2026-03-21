# Appendix H: whatsmeow Technical Reference

> This appendix summarizes findings from 8 deep-dive research agents that analyzed whatsmeow source code, issues, discussions, and API surface (March 2026).

## Key Import Paths

```go
import (
    "go.mau.fi/whatsmeow"                    // Client, SendMessage, Upload, Connect
    "go.mau.fi/whatsmeow/store/sqlstore"      // Session persistence (SQLite/Postgres)
    "go.mau.fi/whatsmeow/types"               // JID, MessageID, ChatPresence
    "go.mau.fi/whatsmeow/types/events"        // All event types
    "go.mau.fi/whatsmeow/proto/waE2E"         // Message protobuf (Conversation, ImageMessage, etc.)
    "go.mau.fi/whatsmeow/proto/waHistorySync" // HistorySync protobuf
    "google.golang.org/protobuf/proto"         // proto.String(), proto.Bool(), etc.
    _ "modernc.org/sqlite"                     // Pure Go SQLite driver (register "sqlite")
)
```

## Session Init with modernc.org/sqlite (confirmed working)

```go
container, err := sqlstore.New(ctx, "sqlite",
    "file:session.db?_foreign_keys=on&_pragma=busy_timeout=10000", nil)
device, err := container.GetFirstDevice(ctx)
client := whatsmeow.NewClient(device, nil)
```

- `sqlstore.New()` with dialect `"sqlite"` works because `dbutil.ParseDialect` uses `strings.HasPrefix(engine, "sqlite")`
- Community-confirmed in whatsmeow issue #70
- `GetFirstDevice()` creates a new device in-memory if none exists (auto-generates NoiseKey, IdentityKey, SignedPreKey)
- Schema auto-migrates via `container.Upgrade(ctx)` (called internally by `New()`)
- 13 tables managed by sqlstore (session, identities, pre-keys, sender-keys, contacts, etc.)

## Typing Indicator API

```go
// Start typing
client.SendChatPresence(ctx, jid, types.ChatPresenceComposing, types.ChatPresenceMediaText)
// Stop typing
client.SendChatPresence(ctx, jid, types.ChatPresencePaused, types.ChatPresenceMediaText)
// Recording audio
client.SendChatPresence(ctx, jid, types.ChatPresenceComposing, types.ChatPresenceMediaAudio)
```

## whatsmeow Error → CLIError Mapping

| whatsmeow Error | CLIError Type | Exit Code | Recovery |
|---|---|---|---|
| `ErrNotLoggedIn` | `auth_error` | 7 | "Run `gowa pair` to authenticate" |
| `ErrNotConnected` | `connection_error` | 5 | "Check daemon status: `gowa daemon status`" |
| `ErrMessageTimedOut` | `server_error` | 5 | "Message may or may not have been delivered. Retry." |
| `ErrNoSession` | `auth_error` | 7 | "Signal session lost, run `gowa pair` again" |
| `ErrQRStoreContainsID` | `usage_error` | 2 | "Already paired. Use `gowa pair --force` to re-pair" |
| `ErrBroadcastListUnsupported` | `usage_error` | 2 | "Broadcast lists not supported" |

## whatsmeow Features Available but NOT in PRD Scope

| Feature | API | Phase |
|---|---|---|
| Message reactions | `BuildReaction()` + `SendMessage()` | Future |
| Message editing | `BuildEdit()` + `SendMessage()` | Future |
| Message revocation | `RevokeMessage()` | Future |
| Phone number validation | `IsOnWhatsApp(ctx, []string)` | Consider for Phase 3 |
| Group management | `CreateGroup()`, `UpdateGroupParticipants()` | Future |
| Profile pictures | `GetProfilePictureInfo()` | Future |
| Newsletter/Channels | `sendNewsletter()` | Future |
| Media download | `DownloadAny()`, `DownloadMediaWithPath()` | Phase 3.1 |
| Clean logout | `Logout(ctx)` | Phase 3 (`gowa unpair`) |

## Documentation Created During Research

| Document | Location | Content |
|---|---|---|
| Connection Flow Reference | `docs/whatsmeow-connection-flow.md` | QR/PairPhone flow, auto-reconnect, session lifecycle |
| This PRD (Appendix H) | Inline | API mapping, error mapping, import paths |
