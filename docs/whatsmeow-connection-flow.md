# whatsmeow Connection + Auth + QR Flow — Deep Dive

> Source: `github.com/tulir/whatsmeow` (main branch, read 2026-03-21)
> Purpose: Map exactly how whatsmeow handles connection for gowa-cli implementation.

---

## 1. NewClient() — Initialization

```go
// Signature:
func NewClient(deviceStore *store.Device, log waLog.Logger) *Client

// deviceStore is REQUIRED — comes from sqlstore:
//   container, _ := sqlstore.New(ctx, "sqlite3", "file:session.db?_foreign_keys=on", nil)
//   device, _ := container.GetFirstDevice(ctx)
//   client := whatsmeow.NewClient(device, logger)

// If logger is nil, defaults to no-op logger.

// What NewClient does internally:
// 1. Creates unique ID prefix (2 random bytes)
// 2. Initializes 3 HTTP clients: mediaHTTP, websocketHTTP, preLoginHTTP
// 3. Sets up node handlers map (message, receipt, notification, success, failure, etc.)
// 4. Creates handler queue channel (buffer 2048)
// 5. Sets defaults:
//    - EnableAutoReconnect = true
//    - AutoTrustIdentity = true
// 6. Returns *Client (NOT connected yet)
```

### Key Client Fields for gowa-cli:
```go
type Client struct {
    Store                  *store.Device    // Session persistence
    EnableAutoReconnect    bool             // Default: true
    InitialAutoReconnect   bool             // If true, retries even first connect
    AutoReconnectErrors    int              // Counter for backoff
    AutoReconnectHook      func(error) bool // Return false to stop reconnecting
    DisableLoginAutoReconnect bool          // If true, won't auto-reconnect on 515
    PrePairCallback        func(jid types.JID, platform, businessName string) bool
    LastSuccessfulConnect  time.Time
}
```

---

## 2. Connect() — WebSocket + Noise Handshake

```go
// Signature:
func (cli *Client) Connect() error
func (cli *Client) ConnectContext(ctx context.Context) error

// FLOW:
// 1. Check if already connected → ErrAlreadyConnected
// 2. Select HTTP client:
//    - Store.ID == nil (no session) → preLoginHTTP
//    - Store.ID != nil (has session) → websocketHTTP
// 3. Create FrameSocket → connect WebSocket to wss://web.whatsapp.com/ws/chat
// 4. Perform Noise_XX_25519_AESGCM_SHA256 handshake:
//    a. Generate ephemeral key pair
//    b. Send ClientHello with ephemeral public key
//    c. Receive ServerHello (with timeout: 20 seconds)
//    d. Verify server certificate chain (2 levels: intermediate + leaf)
//    e. Exchange encrypted identity keys
//    f. Send ClientFinish with encrypted ClientPayload (contains device info)
//    g. Establish NoiseSocket (encrypted bidirectional channel)
// 5. Start keepAliveLoop goroutine
// 6. Start handlerQueueLoop goroutine
// 7. Return nil (success)

// AFTER Connect():
// - If Store.ID == nil → server sends pair-device node → events.QR emitted
// - If Store.ID != nil → server sends success/failure node → events.Connected or events.ConnectFailure

// InitialAutoReconnect behavior:
// If initial connect fails with retryable error (network, 408, 500-504) AND
// both InitialAutoReconnect and EnableAutoReconnect are true:
//   → returns nil (!) and auto-reconnects in background
//   → emits events.Disconnected immediately
```

### Error Cases from Connect:
```go
ErrClientIsNil          // Client is nil
ErrAlreadyConnected     // Already has active WebSocket
// Network errors        → retryable if InitialAutoReconnect
// socket.ErrDialFailed  → retryable
// HTTP 408/500-504      → retryable
// Noise handshake fail  → NOT retryable
```

---

## 3. GetQRChannel() — QR Code Flow

```go
// Signature:
func (cli *Client) GetQRChannel(ctx context.Context) (<-chan QRChannelItem, error)

// MUST be called BEFORE Connect()

// Pre-conditions (returns error if violated):
// - cli != nil                    → ErrClientIsNil
// - !cli.IsConnected()            → ErrQRAlreadyConnected
// - cli.Store.ID == nil           → ErrQRStoreContainsID (already paired!)

// Returns: <-chan QRChannelItem (buffered channel, size 8)

// The channel emits QRChannelItem:
type QRChannelItem struct {
    Event   string         // "code", "error", "success", "timeout", etc.
    Error   error          // Set when Event == "error"
    Code    string         // Raw QR data when Event == "code"
    Timeout time.Duration  // Time until next code
}
```

### QR Code Timing:
```
// Server sends events.QR with a slice of codes (typically 6-8 codes)
// The QR channel emits them one at a time with delays:
//
// Code 1: timeout = 60 seconds (first code gets extra time)
// Code 2: timeout = 20 seconds
// Code 3: timeout = 20 seconds
// Code 4: timeout = 20 seconds
// Code 5: timeout = 20 seconds
// Code 6: timeout = 20 seconds
// ...
// Total: ~60 + (N-1)*20 seconds = ~160 seconds for 6 codes
//
// After all codes expire: QRChannelTimeout emitted, channel closed, client disconnected
```

### QR Channel Terminal Events:
```go
QRChannelSuccess                    // Pairing successful → PairSuccess was received
QRChannelTimeout                    // All QRs expired OR server disconnected
QRChannelErrUnexpectedEvent         // Got Connected/ConnectFailure/LoggedOut (already paired?)
QRChannelClientOutdated             // Client version too old (405)
QRChannelScannedWithoutMultidevice  // QR scanned but phone doesn't have multidevice
QRChannelItem{Event: "error", Error: err}  // Pairing protocol error
```

### QR Data Format:
```go
// Each QR code string contains 4 comma-separated base64 values:
// ref,noisePublicKey,identityPublicKey,advSecretKey
//
// The ref comes from the server's pair-device node.
// The keys come from the local device store.
```

### Complete QR Flow Pseudocode:
```go
// === GOWA-CLI QR FLOW ===
container, _ := sqlstore.New(ctx, "sqlite3", "file:session.db?_foreign_keys=on", nil)
device, _ := container.GetFirstDevice(ctx)

client := whatsmeow.NewClient(device, log)

if client.Store.ID == nil {
    // NO SESSION → need to pair
    qrChan, err := client.GetQRChannel(ctx)  // BEFORE Connect!
    if err != nil { panic(err) }

    err = client.Connect()
    if err != nil { panic(err) }

    for item := range qrChan {
        switch item.Event {
        case "code":
            // Render item.Code as QR code
            // item.Timeout tells you when next code comes
        case "error":
            // item.Error has the pairing error
        default:
            // Terminal event: "success", "timeout", etc.
            if item == whatsmeow.QRChannelSuccess {
                // Paired! Session saved to store automatically.
                // Connection will be closed and you need to reconnect.
            }
        }
    }
} else {
    // HAS SESSION → just connect
    err := client.Connect()
    // Wait for events.Connected
}
```

---

## 4. PairPhone() — Phone Number Pairing (Alternative to QR)

```go
// Signature:
func (cli *Client) PairPhone(
    ctx context.Context,
    phone string,                   // International format, e.g. "5511999999999"
    showPushNotification bool,      // Show notification on phone
    clientType PairClientType,      // PairClientChrome, PairClientFirefox, etc.
    clientDisplayName string,       // Format: "Browser (OS)", e.g. "Chrome (Linux)"
) (string, error)

// IMPORTANT: Must be called AFTER Connect() AND after receiving first QR code event.
// The websocket must be fully established before this call.
//
// Recommended: Wait for first item from GetQRChannel or sleep ~1 second after Connect.

// Returns: linking code as "XXXX-XXXX" string (8 chars, base32 encoded)

// Phone number validation:
// - Must be international (no leading 0)     → ErrPhoneNumberIsNotInternational
// - Must be > 6 digits                       → ErrPhoneNumberTooShort
// - Non-numeric chars are stripped automatically

// Timeout: ~160 seconds (same as QR timeout — websocket closes when QRs run out)
// The linking code itself has unknown exact expiry, but is bounded by the QR timeout.

// FLOW:
// 1. Generate ephemeral key pair + random linking code
// 2. Encrypt ephemeral public key with PBKDF2(linkingCode, salt, 2^17, SHA256) + AES-CTR
// 3. Send IQ to server: link_code_companion_reg stage=companion_hello
// 4. Server returns pairing_ref
// 5. Return formatted code "XXXX-XXXX"
// 6. User enters code on phone
// 7. Server sends notification with wrapped primary ephemeral pub
// 8. Decrypt, compute DH shared secret, exchange key bundle
// 9. PairSuccess event emitted (same as QR flow)
```

### PairClientType values:
```go
PairClientChrome          // 1
PairClientEdge            // 2
PairClientFirefox         // 3
PairClientIE              // 4
PairClientOpera           // 5
PairClientSafari          // 6
PairClientElectron        // 7
PairClientUWP             // 8
PairClientOtherWebClient  // 9
```

---

## 5. Disconnect() — Clean Disconnection

```go
// Signature:
func (cli *Client) Disconnect()

// What it does:
// 1. Acquires socket lock
// 2. Sets expectedDisconnect flag (prevents auto-reconnect)
// 3. Stops the NoiseSocket (closes WebSocket)
// 4. Sets socket = nil
// 5. Clears all pending response waiters
// 6. Clears delayed message requests

// DOES NOT:
// - Delete session data
// - Emit Disconnected event (that's only for server-initiated disconnects)
// - Clear Store.ID

// For full logout (unpair device):
func (cli *Client) Logout(ctx context.Context) error
// 1. Sends remove-companion-device IQ to server
// 2. Calls Disconnect()
// 3. Calls Store.Delete() to remove all local session data
```

### Other Disconnect Methods:
```go
// Force reconnect (disconnect + auto-reconnect):
func (cli *Client) ResetConnection()

// Check connection state:
func (cli *Client) IsConnected() bool  // WebSocket connected
func (cli *Client) IsLoggedIn() bool   // Authenticated (post-handshake success)

// Wait for connection to be fully established:
func (cli *Client) WaitForConnection(timeout time.Duration) bool
```

---

## 6. Session Persistence — Store System

```go
// The store uses SQLite (or Postgres) via sqlstore package.

// === CONTAINER (manages multiple sessions) ===
container, err := sqlstore.New(ctx, "sqlite3", "file:session.db?_foreign_keys=on", nil)

// Get existing session or create new:
device, err := container.GetFirstDevice(ctx)     // First device or new
device, err := container.GetDevice(ctx, jid)      // Specific JID
devices, err := container.GetAllDevices(ctx)       // All sessions

// Create blank device (for new pairing):
device := container.NewDevice()
// Generates: NoiseKey, IdentityKey, RegistrationID, AdvSecretKey, SignedPreKey

// === DEVICE (single session) ===
type Device struct {
    ID              *types.JID       // nil before pairing, set after
    LID             types.JID        // Linked ID
    RegistrationID  uint32
    NoiseKey        *keys.KeyPair    // For Noise protocol handshake
    IdentityKey     *keys.KeyPair    // Signal identity
    SignedPreKey    *keys.PreKey
    AdvSecretKey    []byte           // Account device verification
    Account         *waAdv.ADVSignedDeviceIdentity
    Platform        string           // "smba" / "android" etc.
    BusinessName    string
    PushName        string

    // Sub-stores:
    Identities      IdentityStore    // Signal identity keys
    Sessions        SessionStore     // Signal sessions
    PreKeys         PreKeyStore      // Signal pre-keys
    SenderKeys      SenderKeyStore   // Group message keys
    AppStateKeys    AppStateSyncKeyStore
    AppState        AppStateStore
    Contacts        ContactStore
    ChatSettings    ChatSettingsStore
    MsgSecrets      MsgSecretStore
    PrivacyTokens   PrivacyTokenStore
}

// Session is saved automatically after successful pairing.
// Save is also called on reconnect to update LID.
func (device *Device) Save(ctx context.Context) error
func (device *Device) Delete(ctx context.Context) error
```

### What determines "has session" vs "needs pairing":
```go
// Simple check:
if client.Store.ID == nil {
    // No session → needs QR/phone pairing
} else {
    // Has session → just Connect()
}
```

---

## 7. Auto-Reconnect System

```go
// Enabled by default (EnableAutoReconnect = true)
// Backoff: N * 2 seconds (where N = AutoReconnectErrors count)

// Auto-reconnect triggers:
// 1. Server closes WebSocket (remote disconnect)
// 2. Network error during active connection
// 3. Keepalive failures exceeding 3 minutes
// 4. Stream error code 515 (server restart)
// 5. Service unavailable (503) connect failures

// Auto-reconnect does NOT trigger:
// 1. After Disconnect() (expectedDisconnect flag set)
// 2. After Logout()
// 3. When Store.ID is nil (not paired)
// 4. Connect failures for: LoggedOut, TempBan, ClientOutdated
// 5. Device removed (401 + device_removed)
// 6. Stream replaced (another client using same session)

// Hook to control reconnection:
client.AutoReconnectHook = func(err error) bool {
    // Return false to stop reconnecting
    return true
}
```

### Keepalive System:
```go
// Interval: random between 20-30 seconds
// Response deadline: 10 seconds
// Max fail time before forced reconnect: 3 minutes
//
// On timeout: emits events.KeepAliveTimeout{ErrorCount, LastSuccess}
// On recovery: emits events.KeepAliveRestored{}
```

---

## 8. Error Handling — Complete Error Map

### Connection Errors:
```go
ErrClientIsNil              // Client pointer is nil
ErrAlreadyConnected         // Already has active WebSocket
ErrNotConnected             // No active WebSocket
ErrNotLoggedIn              // Store has no device JID
```

### QR/Pairing Errors:
```go
ErrQRAlreadyConnected             // GetQRChannel called after Connect
ErrQRStoreContainsID              // GetQRChannel but already paired
ErrPairInvalidDeviceIdentityHMAC  // Pairing HMAC mismatch
ErrPairInvalidDeviceSignature     // Pairing signature invalid
ErrPairRejectedLocally            // PrePairCallback returned false
ErrPhoneNumberTooShort            // PairPhone: number too short
ErrPhoneNumberIsNotInternational  // PairPhone: starts with 0
```

### Stream Errors (post-connect):
```go
// Code 515: Server restart → auto-reconnect
// Code 401 + device_removed: Unlinked → LoggedOut event + session deleted
// Code 503: Service unavailable → auto-reconnect
// "replaced" conflict: Another client connected → StreamReplaced event
```

### Connect Failure Reasons:
```go
ConnectFailureLoggedOut          // Unlinked
ConnectFailureTempBanned         // Temporary ban
ConnectFailureClientOutdated     // Version too old (405)
ConnectFailureCATInvalid         // CAT auth invalid
ConnectFailureCATExpired         // CAT auth expired
ConnectFailureServiceUnavailable // 503 → auto-reconnect
ConnectFailureInternalServerError // 500 → auto-reconnect
```

---

## 9. Event Flow Summary for gowa-cli

```
NEW SESSION (QR):
  GetQRChannel() → Connect() → [QR events] → PairSuccess → Disconnect (auto) → Connect() → Connected

NEW SESSION (Phone):
  GetQRChannel() → Connect() → [first QR item] → PairPhone() → PairSuccess → Disconnect (auto) → Connect() → Connected

EXISTING SESSION:
  Connect() → Connected

RECONNECT (auto):
  Disconnected → autoReconnect (backoff) → Connected

LOGOUT:
  Logout() → session deleted → done (no events)

KICKED:
  stream:error 401 → LoggedOut → session deleted (auto)

REPLACED:
  stream:error replaced → StreamReplaced → done (no auto-reconnect)
```

---

## 10. Mapping to gowa-cli PRD Requirements

| PRD Requirement | whatsmeow Implementation |
|---|---|
| Multi-session management | `sqlstore.Container` + `GetDevice(jid)` / `GetAllDevices()` |
| QR code pairing | `GetQRChannel()` → render QR → wait for `QRChannelSuccess` |
| Phone code pairing | `PairPhone()` after first QR event |
| Session persistence | SQLite via `sqlstore` (auto-saved on pair) |
| Reconnection | Built-in `EnableAutoReconnect` with exponential backoff |
| Clean disconnect | `Disconnect()` (keeps session) vs `Logout()` (deletes session) |
| Connection status | `IsConnected()` + `IsLoggedIn()` + `WaitForConnection(timeout)` |
| Keepalive | Automatic 20-30s ping loop, 3min max fail before reconnect |
| Proxy support | `SetProxyAddress()` / `SetProxy()` / `SetSOCKSProxy()` |
| Event handling | `AddEventHandler(func(evt any))` — type-switch on event types |
