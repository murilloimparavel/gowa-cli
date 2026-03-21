# Appendix A: whatsmeow Key Concepts

Reference for the development squad:

## Connection Flow
```
sqlstore.Container → whatsmeow.NewClient(deviceStore) → client.Connect() → WebSocket to WhatsApp
```

## Event System
```go
client.AddEventHandler(func(evt interface{}) {
    switch v := evt.(type) {
    case *events.Message:        // incoming message
    case *events.HistorySync:    // message history from phone
    case *events.PairSuccess:    // QR/phone pairing completed
    case *events.Connected:      // WebSocket connected
    case *events.Disconnected:   // WebSocket disconnected
    case *events.StreamReplaced: // another device took over
    case *events.TemporaryBan:   // rate limited by WhatsApp
    }
})
```

## Sending Messages
```go
// Text
msg := &waProto.Message{Conversation: proto.String("Hello")}
resp, err := client.SendMessage(ctx, recipientJID, msg)

// Image (requires upload first)
uploaded, err := client.Upload(ctx, imageBytes, whatsmeow.MediaImage)
msg := &waProto.Message{ImageMessage: &waProto.ImageMessage{
    URL:           proto.String(uploaded.URL),
    DirectPath:    proto.String(uploaded.DirectPath),
    MediaKey:      uploaded.MediaKey,
    FileEncSHA256: uploaded.FileEncSHA256,
    FileSHA256:    uploaded.FileSHA256,
    FileLength:    proto.Uint64(uint64(len(imageBytes))),
    Mimetype:      proto.String("image/jpeg"),
    Caption:       proto.String("caption"),
}}
resp, err := client.SendMessage(ctx, recipientJID, msg)

// Document (similar to image)
uploaded, err := client.Upload(ctx, fileBytes, whatsmeow.MediaDocument)
msg := &waProto.Message{DocumentMessage: &waProto.DocumentMessage{...}}
```

## QR Pairing
```go
qrChan, _ := cli.GetQRChannel(ctx)
err := cli.Connect()
for evt := range qrChan {
    if evt.Event == "code" {
        qrterminal.GenerateHalfBlock(evt.Code, qrterminal.L, os.Stderr)
    } else if evt.Event == "success" {
        break
    }
}
```

## Phone Pairing
```go
err := cli.Connect()
// Wait for QR event, then:
code, err := cli.PairPhone(phone, true, whatsmeow.PairClientChrome, "GOWA CLI")
fmt.Println("Code:", code) // User enters this on phone
// Wait for PairSuccess event
```
