package daemon

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/gofrs/flock"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"google.golang.org/protobuf/proto"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
	"gopkg.in/natefinch/lumberjack.v2"

	"github.com/murilloimparavel/gowa-cli/internal/config"
	"github.com/murilloimparavel/gowa-cli/internal/msgstore"
	"github.com/murilloimparavel/gowa-cli/internal/privacy"
	"github.com/murilloimparavel/gowa-cli/internal/safety"
	"github.com/murilloimparavel/gowa-cli/internal/whatsapp"
)

// Connection status constants.
const (
	ConnStatusConnected    = "connected"
	ConnStatusReconnecting = "reconnecting"
	ConnStatusBanned       = "banned"
	ConnStatusLoggedOut    = "logged_out"
	ConnStatusKAFailing    = "keepalive_failing"
)

// Daemon manages the WhatsApp connection daemon.
type Daemon struct {
	paths      *Paths
	lock       *flock.Flock
	server     *Server
	wa         *whatsapp.WaClient
	store      *msgstore.MsgStore
	cb         *safety.CircuitBreaker
	privacy         *privacy.ConstraintEngine
	autoPresence    bool
	autoLinkPreview bool
	events          *EventWriter
	started         time.Time
	connStatus      atomic.Value // stores string: connected, reconnecting, banned, logged_out, keepalive_failing
	cancelFunc      context.CancelFunc
}

// Start spawns the daemon as a background process.
func Start(paths *Paths, idleTimeout time.Duration) (int, error) {
	// Clean stale files
	CleanStale(paths)

	// Check if already running
	if running, pid := IsRunning(paths.PID); running {
		return pid, fmt.Errorf("daemon already running (PID: %d)", pid)
	}

	// Check session exists
	if _, err := os.Stat(paths.SessionDB); os.IsNotExist(err) {
		return 0, fmt.Errorf("no WhatsApp session found. Run 'gowa pair' first")
	}

	// Ensure log directory exists
	if err := os.MkdirAll(filepath.Dir(paths.Log), 0700); err != nil {
		return 0, fmt.Errorf("creating log directory: %w", err)
	}

	// Open log file for spawned process stdout/stderr
	logFile, err := os.OpenFile(paths.Log, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return 0, fmt.Errorf("opening log file: %w", err)
	}

	// Spawn daemon process (log rotation handled inside RunForeground via lumberjack)
	exe, err := os.Executable()
	if err != nil {
		logFile.Close()
		return 0, fmt.Errorf("getting executable path: %w", err)
	}

	cmd := exec.Command(exe, "daemon", "start", "--foreground", "--idle-timeout", idleTimeout.String())
	setSysProcAttr(cmd)
	cmd.Stdout = logFile
	cmd.Stderr = logFile

	if err := cmd.Start(); err != nil {
		logFile.Close()
		return 0, fmt.Errorf("starting daemon: %w", err)
	}

	pid := cmd.Process.Pid
	logFile.Close()

	// Release the process so it runs independently
	cmd.Process.Release()

	// Wait for socket to appear (up to 5 seconds)
	for i := 0; i < 50; i++ {
		time.Sleep(100 * time.Millisecond)
		if _, err := os.Stat(paths.Socket); err == nil {
			return pid, nil
		}
	}

	return pid, fmt.Errorf("daemon started (PID: %d) but socket not ready after 5s — check 'gowa daemon logs'", pid)
}

// Stop sends SIGTERM to the daemon and waits for it to exit.
func Stop(paths *Paths) error {
	running, pid := IsRunning(paths.PID)
	if !running {
		CleanStale(paths)
		return fmt.Errorf("daemon is not running")
	}

	process, err := os.FindProcess(pid)
	if err != nil {
		return fmt.Errorf("finding process %d: %w", pid, err)
	}

	// Send SIGTERM
	if err := process.Signal(syscall.SIGTERM); err != nil {
		return fmt.Errorf("sending SIGTERM: %w", err)
	}

	// Wait up to 5 seconds
	for i := 0; i < 50; i++ {
		time.Sleep(100 * time.Millisecond)
		if !IsProcessRunning(pid) {
			CleanStale(paths)
			return nil
		}
	}

	// Force kill
	process.Signal(syscall.SIGKILL)
	time.Sleep(500 * time.Millisecond)
	CleanStale(paths)
	return nil
}

// RunForeground runs the daemon in the foreground (called by --foreground flag).
// eventFilter is a comma-separated list of event types to emit (empty = no events).
func RunForeground(paths *Paths, idleTimeout time.Duration, eventFilter string) error {
	// Acquire lock
	lock, err := AcquireLock(paths.Lock)
	if err != nil {
		return err
	}
	defer lock.Unlock()

	// Write PID
	if err := WritePID(paths.PID); err != nil {
		return fmt.Errorf("writing PID: %w", err)
	}
	defer os.Remove(paths.PID)

	// Set up log rotation (5MB max, 3 backups)
	logWriter := &lumberjack.Logger{
		Filename:   paths.Log,
		MaxSize:    5, // MB
		MaxBackups: 3,
	}
	defer logWriter.Close()

	// Configure slog to write to rotating log file
	logHandler := slog.NewJSONHandler(logWriter, &slog.HandlerOptions{Level: slog.LevelInfo})
	slog.SetDefault(slog.New(logHandler))

	slog.Info("daemon starting", "pid", os.Getpid())

	// Initialize WhatsApp client
	wa, err := whatsapp.NewWaClient(context.Background(), paths.SessionDB, waLog.Stdout("GOWA", "INFO", false))
	if err != nil {
		return fmt.Errorf("creating WhatsApp client: %w", err)
	}

	if wa.NeedsPairing() {
		wa.Close()
		return fmt.Errorf("no WhatsApp session. Run 'gowa pair' first")
	}

	// Initialize message store
	store, err := msgstore.NewMsgStore(paths.MsgDB)
	if err != nil {
		wa.Close()
		return fmt.Errorf("opening message store: %w", err)
	}

	// Create RPC server
	server, err := NewServer(paths.Socket, paths.Token, idleTimeout)
	if err != nil {
		store.Close()
		wa.Close()
		return fmt.Errorf("creating server: %w", err)
	}

	ctx, cancel := context.WithCancel(context.Background())

	// Circuit breaker: 5 failures in 30min window → 30min cooldown
	cb := safety.NewCircuitBreaker(5, 30*time.Minute, 30*time.Minute)

	// Load config for privacy, presence, and audit
	var privacyEngine *privacy.ConstraintEngine
	autoPresence := true
	cfg, cfgErr := config.New()
	autoLinkPreview := true
	if cfgErr == nil {
		privacyEngine = cfg.PrivacyEngine()
		autoPresence = cfg.AutoPresence()
		autoLinkPreview = cfg.AutoLinkPreview()

		// Initialize audit hashing
		if cfg.AuditHashRecipients() {
			salt, saltErr := safety.LoadOrCreateSalt(safety.DefaultSaltPath())
			if saltErr == nil {
				safety.InitAuditHashing(salt)
			} else {
				slog.Warn("failed to load audit salt, hashing disabled", "error", saltErr)
			}
		}

		// Initialize alias resolver
		aliases := cfg.Aliases()
		if len(aliases) > 0 {
			lookup := make(map[string]string, len(aliases))
			for name, jid := range aliases {
				lookup[strings.ToLower(name)] = jid
			}
			whatsapp.SetAliasResolver(func(input string) (string, bool) {
				if jid, ok := lookup[strings.ToLower(input)]; ok {
					return jid, true
				}
				return "", false
			})
		}

		// Enforce audit retention
		auditPath := safety.DefaultAuditPath()
		if removed, err := safety.EnforceRetention(auditPath, cfg.AuditRetentionDays()); err != nil {
			slog.Warn("audit retention enforcement failed", "error", err)
		} else if removed > 0 {
			slog.Info("audit retention enforced", "removed", removed, "retention_days", cfg.AuditRetentionDays())
		}
	} else {
		privacyEngine = privacy.NewConstraintEngine("full", nil)
	}

	// Setup event writer
	filterTypes := ParseEventFilter(eventFilter)
	eventWriter := NewEventWriter(filterTypes)
	if eventFilter != "" {
		// Write events to stderr
		eventWriter.AddWriter(os.Stderr)
		// Also write to event log file
		if eventFile, err := OpenEventLogFile(paths); err == nil {
			defer eventFile.Close()
			eventWriter.AddWriter(eventFile)
		}
	} else {
		// Always write to event log file (for gowa daemon logs --events)
		if eventFile, err := OpenEventLogFile(paths); err == nil {
			defer eventFile.Close()
			eventWriter.AddWriter(eventFile)
		}
	}

	d := &Daemon{
		paths:           paths,
		lock:            lock,
		server:          server,
		wa:              wa,
		store:           store,
		cb:              cb,
		privacy:         privacyEngine,
		autoPresence:    autoPresence,
		autoLinkPreview: autoLinkPreview,
		events:          eventWriter,
		started:         time.Now(),
		cancelFunc:      cancel,
	}
	d.connStatus.Store(ConnStatusReconnecting)

	// Best practice: integrate CircuitBreaker with whatsmeow's AutoReconnectHook.
	// When the CB is open (too many consecutive failures), the hook returns false
	// and whatsmeow skips the reconnection attempt. This prevents aggressive
	// reconnection loops that WhatsApp could interpret as abusive behavior.
	wa.UnderlyingClient().AutoReconnectHook = func(err error) bool {
		return cb.Allow() == nil
	}

	// Register RPC handlers
	d.registerHandlers()

	// Register WhatsApp event handlers
	d.registerEventHandlers()

	// Connect to WhatsApp
	defer cancel()

	if err := wa.Connect(ctx); err != nil {
		server.Shutdown()
		store.Close()
		wa.Close()
		os.Remove(paths.Socket)
		os.Remove(paths.Token)
		return err
	}

	d.connStatus.Store(ConnStatusConnected)
	slog.Info("daemon started, WhatsApp connected")

	// Handle signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGTERM, syscall.SIGINT)

	// Run server in goroutine (safeGo for panic protection)
	serverDone := make(chan error, 1)
	whatsapp.SafeGo(func() {
		serverDone <- server.Serve()
	})

	// Wait for signal, server shutdown, or permanent disconnect
	select {
	case sig := <-sigChan:
		slog.Info("received signal, shutting down", "signal", sig)
	case err := <-serverDone:
		if err != nil {
			slog.Error("server error", "error", err)
		} else {
			slog.Info("server stopped (idle timeout)")
		}
	case <-ctx.Done():
		connStatus := d.connStatus.Load().(string)
		slog.Info("permanent disconnect, shutting down", "status", connStatus)
	}

	// Graceful shutdown with 10s hard deadline.
	// Design decision: 10 seconds is enough for WhatsApp disconnect + SQLite WAL
	// flush + socket cleanup. If anything hangs beyond that, force-exit to avoid
	// leaving an orphaned daemon that blocks future starts.
	shutdownDone := make(chan struct{})
	time.AfterFunc(10*time.Second, func() {
		select {
		case <-shutdownDone:
			return // already done
		default:
			slog.Error("graceful shutdown timeout exceeded, forcing exit")
			os.Remove(paths.PID)
			os.Remove(paths.Socket)
			os.Remove(paths.Token)
			os.Exit(1)
		}
	})

	slog.Info("starting graceful shutdown")

	// 1. Stop accepting new RPC requests
	server.Shutdown()

	// 2. Disconnect WhatsApp and flush session DB (container.Close flushes SQLite WAL)
	if err := wa.Close(); err != nil {
		slog.Error("error closing WhatsApp client", "error", err)
	}

	// 3. Close message store
	if err := store.Close(); err != nil {
		slog.Error("error closing message store", "error", err)
	}

	// 4. Clean up files
	os.Remove(paths.Socket)
	os.Remove(paths.Token)

	close(shutdownDone)
	slog.Info("daemon stopped cleanly")

	return nil
}

func (d *Daemon) registerEventHandlers() {
	// Save incoming messages to store
	d.wa.OnMessage(func(evt *events.Message) {
		slog.Debug("message received",
			"chat", evt.Info.Chat.String(),
			"sender", evt.Info.Sender.String(),
			"id", evt.Info.ID,
		)

		// Emit message.received event
		d.events.Emit(EventMessageReceived, map[string]interface{}{
			"chat":      evt.Info.Chat.String(),
			"sender":    evt.Info.Sender.String(),
			"id":        string(evt.Info.ID),
			"type":      detectMsgType(evt.Message),
			"is_group":  evt.Info.IsGroup,
			"push_name": evt.Info.PushName,
		})

		// Handle protocol messages (edit, revoke) separately
		if proto := evt.Message.GetProtocolMessage(); proto != nil {
			key := proto.GetKey()
			if key != nil {
				chatJID := evt.Info.Chat.String()
				switch proto.GetType() {
				case waE2E.ProtocolMessage_MESSAGE_EDIT:
					if edited := proto.GetEditedMessage(); edited != nil {
						newText := extractMsgText(edited)
						if err := d.store.UpdateMessageText(key.GetID(), chatJID, newText); err != nil {
							slog.Error("failed to update edited message", "id", key.GetID(), "error", err)
						}
					}
				case waE2E.ProtocolMessage_REVOKE:
					if err := d.store.MarkMessageRevoked(key.GetID(), chatJID); err != nil {
						slog.Error("failed to mark message revoked", "id", key.GetID(), "error", err)
					}
				}
			}
			return
		}

		// Handle reaction messages separately
		if reaction := evt.Message.GetReactionMessage(); reaction != nil {
			key := reaction.GetKey()
			if key != nil {
				chatJID := evt.Info.Chat.String()
				r := &msgstore.Reaction{
					MessageID: key.GetID(),
					ChatJID:   chatJID,
					SenderJID: evt.Info.Sender.String(),
					Emoji:     reaction.GetText(),
					Timestamp: evt.Info.Timestamp.Unix(),
				}
				if err := d.store.SaveReaction(r); err != nil {
					slog.Error("failed to save reaction", "error", err)
				}
			}
			return
		}

		chatJID := evt.Info.Chat.String()
		senderJID := evt.Info.Sender.String()
		msgType := detectMsgType(evt.Message)
		text := extractMsgText(evt.Message)
		replyTo := extractReplyTo(evt.Message)

		// Serialize proto for raw_json (needed by forward, media download, business parsing)
		var rawJSON string
		if protoBytes, err := proto.Marshal(evt.Message); err == nil {
			rawJSON = string(protoBytes)
		}

		// Upsert chat FIRST (FK requirement: messages.chat_jid -> chats.jid)
		preview := text
		if len(preview) > 100 {
			preview = preview[:100]
		}
		chat := &msgstore.Chat{
			JID:              chatJID,
			Name:             evt.Info.PushName,
			IsGroup:          evt.Info.IsGroup,
			LastMsgTimestamp: evt.Info.Timestamp.Unix(),
			LastMsgPreview:   preview,
		}
		if err := d.store.UpsertChat(chat); err != nil {
			slog.Error("failed to upsert chat", "jid", chatJID, "error", err)
		}

		// Save message (after chat row exists)
		msg := &msgstore.Message{
			ID:        string(evt.Info.ID),
			ChatJID:   chatJID,
			SenderJID: senderJID,
			Timestamp: evt.Info.Timestamp.Unix(),
			Type:      msgType,
			Text:      text,
			MediaType: evt.Info.MediaType,
			IsFromMe:  evt.Info.IsFromMe,
			ReplyTo:   replyTo,
			RawJSON:   rawJSON,
		}
		if err := d.store.SaveMessage(msg); err != nil {
			slog.Error("failed to save message", "id", evt.Info.ID, "error", err)
		}

		// Increment unread for messages NOT from me
		if !evt.Info.IsFromMe {
			if err := d.store.IncrementUnread(chatJID); err != nil {
				slog.Error("failed to increment unread", "jid", chatJID, "error", err)
			}
		}

		// Upsert contact with sender push name
		if evt.Info.PushName != "" {
			contact := &msgstore.Contact{
				JID:      senderJID,
				PushName: evt.Info.PushName,
			}
			if err := d.store.UpsertContact(contact); err != nil {
				slog.Error("failed to upsert contact", "jid", senderJID, "error", err)
			}
		}
	})

	// Handle history sync — persist synced messages via same path
	d.wa.OnHistorySync(func(evt *events.HistorySync) {
		data := evt.Data
		conversations := data.GetConversations()
		slog.Info("history sync received",
			"type", data.GetSyncType(),
			"conversations", len(conversations),
		)

		for _, conv := range conversations {
			chatJID := conv.GetID()
			isGroup := strings.HasSuffix(chatJID, "@g.us")
			name := conv.GetName()
			if name == "" {
				name = conv.GetDisplayName()
			}

			// Upsert chat
			chat := &msgstore.Chat{
				JID:             chatJID,
				Name:            name,
				IsGroup:         isGroup,
				LastMsgTimestamp: int64(conv.GetLastMsgTimestamp()),
				UnreadCount:     int(conv.GetUnreadCount()),
				Archived:        conv.GetArchived(),
				Pinned:          conv.GetPinned() > 0,
				MutedUntil:      int64(conv.GetMuteEndTime()),
			}
			if err := d.store.UpsertChat(chat); err != nil {
				slog.Error("failed to upsert chat from history", "jid", chatJID, "error", err)
				continue
			}

			// Save messages from history
			for _, hsMsg := range conv.GetMessages() {
				webMsg := hsMsg.GetMessage()
				if webMsg == nil {
					continue
				}
				key := webMsg.GetKey()
				if key == nil {
					continue
				}
				waMsg := webMsg.GetMessage()

				senderJID := key.GetRemoteJID()
				if isGroup && key.GetParticipant() != "" {
					senderJID = key.GetParticipant()
				}
				if webMsg.GetParticipant() != "" {
					senderJID = webMsg.GetParticipant()
				}

				msg := &msgstore.Message{
					ID:        key.GetID(),
					ChatJID:   chatJID,
					SenderJID: senderJID,
					Timestamp: int64(webMsg.GetMessageTimestamp()),
					IsFromMe:  key.GetFromMe(),
					Type:      detectMsgType(waMsg),
					Text:      extractMsgText(waMsg),
					ReplyTo:   extractReplyTo(waMsg),
				}
				if err := d.store.SaveMessage(msg); err != nil {
					slog.Error("failed to save history message", "id", key.GetID(), "error", err)
				}
			}

			// Update last message preview from newest message
			if msgs := conv.GetMessages(); len(msgs) > 0 {
				// Messages come newest-first typically
				for _, hsMsg := range msgs {
					webMsg := hsMsg.GetMessage()
					if webMsg == nil || webMsg.GetMessage() == nil {
						continue
					}
					text := extractMsgText(webMsg.GetMessage())
					if text != "" {
						if len(text) > 100 {
							text = text[:100]
						}
						chat.LastMsgPreview = text
						_ = d.store.UpsertChat(chat)
						break
					}
				}
			}
		}

		// Save push names from history sync
		for _, pn := range data.GetPushnames() {
			if pn.GetID() != "" && pn.GetPushname() != "" {
				contact := &msgstore.Contact{
					JID:      pn.GetID(),
					PushName: pn.GetPushname(),
				}
				if err := d.store.UpsertContact(contact); err != nil {
					slog.Error("failed to upsert contact from history", "jid", pn.GetID(), "error", err)
				}
			}
		}

		slog.Info("history sync processed", "conversations", len(conversations))
	})

	// Handle disconnect — transient, whatsmeow auto-reconnects
	d.wa.OnDisconnect(func(evt *events.Disconnected) {
		slog.Warn("WhatsApp disconnected, will auto-reconnect")
		d.connStatus.Store(ConnStatusReconnecting)
		d.cb.RecordFailure()
		d.events.Emit(EventDisconnected, nil)
	})

	// Register handlers for additional event types via underlying client
	waCli := d.wa.UnderlyingClient()

	waCli.AddEventHandler(func(evt any) {
		switch e := evt.(type) {
		case *events.Connected:
			slog.Info("WhatsApp connected")
			d.connStatus.Store(ConnStatusConnected)
			d.cb.RecordSuccess()
			d.events.Emit(EventConnected, nil)

		case *events.LoggedOut:
			slog.Error("WhatsApp logged out — session expired, need re-pair",
				"on_connect", e.OnConnect,
				"reason", e.Reason,
			)
			d.connStatus.Store(ConnStatusLoggedOut)
			d.events.Emit(EventLoggedOut, map[string]interface{}{"reason": e.Reason.String()})
			if d.cancelFunc != nil {
				d.cancelFunc()
			}

		case *events.StreamReplaced:
			slog.Error("WhatsApp stream replaced — another client connected with same session")
			d.connStatus.Store(ConnStatusLoggedOut)
			if d.cancelFunc != nil {
				d.cancelFunc()
			}

		case *events.TemporaryBan:
			slog.Error("WhatsApp temporary ban",
				"code", e.Code,
				"expire", e.Expire,
			)
			d.connStatus.Store(ConnStatusBanned)
			d.events.Emit(EventError, map[string]interface{}{"type": "temporary_ban", "code": e.Code, "expire": e.Expire.String()})

		case *events.ClientOutdated:
			slog.Error("WhatsApp client outdated — update required")
			d.connStatus.Store(ConnStatusLoggedOut)
			if d.cancelFunc != nil {
				d.cancelFunc()
			}

		case *events.ConnectFailure:
			slog.Error("WhatsApp connect failure",
				"reason", e.Reason,
				"message", e.Message,
			)
			// Permanent failures (401 LoggedOut, 406 Unknown Logout)
			switch e.Reason {
			case events.ConnectFailureLoggedOut, events.ConnectFailureUnknownLogout:
				d.connStatus.Store(ConnStatusLoggedOut)
				if d.cancelFunc != nil {
					d.cancelFunc()
				}
			default:
				d.connStatus.Store(ConnStatusReconnecting)
				d.cb.RecordFailure()
			}

		case *events.KeepAliveTimeout:
			slog.Warn("WhatsApp keepalive timeout",
				"error_count", e.ErrorCount,
				"last_success", e.LastSuccess,
			)
			d.connStatus.Store(ConnStatusKAFailing)
			d.events.Emit(EventError, map[string]interface{}{"type": "keepalive_timeout", "error_count": e.ErrorCount})

		case *events.KeepAliveRestored:
			slog.Info("WhatsApp keepalive restored")
			d.connStatus.Store(ConnStatusConnected)
		}
	})
}

// detectMsgType determines the message type from a waE2E.Message.
func base64Encode(data []byte) string {
	return base64.StdEncoding.EncodeToString(data)
}

// truncatePreview truncates a message to 100 chars for chat preview.
func truncatePreview(s string) string {
	if len(s) > 100 {
		return s[:100]
	}
	return s
}

func detectMsgType(msg *waE2E.Message) string {
	if msg == nil {
		return "unknown"
	}
	switch {
	case msg.GetConversation() != "" || msg.GetExtendedTextMessage() != nil:
		return "text"
	case msg.GetImageMessage() != nil:
		return "image"
	case msg.GetVideoMessage() != nil:
		return "video"
	case msg.GetAudioMessage() != nil:
		return "audio"
	case msg.GetDocumentMessage() != nil:
		return "document"
	case msg.GetStickerMessage() != nil:
		return "sticker"
	case msg.GetContactMessage() != nil:
		return "contact"
	case msg.GetLocationMessage() != nil:
		return "location"
	// Business message types
	case msg.GetListMessage() != nil:
		return "list"
	case msg.GetListResponseMessage() != nil:
		return "list_response"
	case msg.GetTemplateMessage() != nil:
		return "template"
	case msg.GetTemplateButtonReplyMessage() != nil:
		return "template_reply"
	case msg.GetProductMessage() != nil:
		return "product"
	case msg.GetOrderMessage() != nil:
		return "order"
	case msg.GetButtonsMessage() != nil:
		return "buttons"
	case msg.GetButtonsResponseMessage() != nil:
		return "buttons_response"
	default:
		return "unknown"
	}
}

// extractMsgText extracts human-readable text from a waE2E.Message.
func extractMsgText(msg *waE2E.Message) string {
	if msg == nil {
		return ""
	}
	if msg.GetConversation() != "" {
		return msg.GetConversation()
	}
	if ext := msg.GetExtendedTextMessage(); ext != nil {
		return ext.GetText()
	}
	if img := msg.GetImageMessage(); img != nil {
		return img.GetCaption()
	}
	if vid := msg.GetVideoMessage(); vid != nil {
		return vid.GetCaption()
	}
	if doc := msg.GetDocumentMessage(); doc != nil {
		if doc.GetTitle() != "" {
			return doc.GetTitle()
		}
		return doc.GetFileName()
	}
	// Business message types
	if list := msg.GetListMessage(); list != nil {
		if list.GetTitle() != "" {
			return list.GetTitle()
		}
		return list.GetDescription()
	}
	if listResp := msg.GetListResponseMessage(); listResp != nil {
		return listResp.GetTitle()
	}
	if tmpl := msg.GetTemplateMessage(); tmpl != nil {
		if hydratedTmpl := tmpl.GetHydratedTemplate(); hydratedTmpl != nil {
			return hydratedTmpl.GetHydratedContentText()
		}
	}
	if tmplReply := msg.GetTemplateButtonReplyMessage(); tmplReply != nil {
		return tmplReply.GetSelectedDisplayText()
	}
	if product := msg.GetProductMessage(); product != nil {
		if pm := product.GetProduct(); pm != nil {
			return pm.GetTitle()
		}
	}
	if order := msg.GetOrderMessage(); order != nil {
		return order.GetMessage()
	}
	if btns := msg.GetButtonsMessage(); btns != nil {
		return btns.GetContentText()
	}
	if btnsResp := msg.GetButtonsResponseMessage(); btnsResp != nil {
		return btnsResp.GetSelectedDisplayText()
	}
	return ""
}

// extractReplyTo extracts the quoted message stanza ID if the message is a reply.
func extractReplyTo(msg *waE2E.Message) string {
	if msg == nil {
		return ""
	}
	if ext := msg.GetExtendedTextMessage(); ext != nil {
		if ci := ext.GetContextInfo(); ci != nil {
			return ci.GetStanzaID()
		}
	}
	if img := msg.GetImageMessage(); img != nil {
		if ci := img.GetContextInfo(); ci != nil {
			return ci.GetStanzaID()
		}
	}
	if vid := msg.GetVideoMessage(); vid != nil {
		if ci := vid.GetContextInfo(); ci != nil {
			return ci.GetStanzaID()
		}
	}
	if doc := msg.GetDocumentMessage(); doc != nil {
		if ci := doc.GetContextInfo(); ci != nil {
			return ci.GetStanzaID()
		}
	}
	return ""
}

func (d *Daemon) registerHandlers() {
	// Daemon management
	d.server.Register("daemon.ping", func(params json.RawMessage) (interface{}, error) {
		return map[string]string{"status": "ok"}, nil
	})

	d.server.Register("daemon.status", func(params json.RawMessage) (interface{}, error) {
		status := map[string]interface{}{
			"running":                true,
			"pid":                    os.Getpid(),
			"uptime_seconds":         int(time.Since(d.started).Seconds()),
			"whatsapp_connected":     d.wa.IsConnected(),
			"connection_status":      d.connStatus.Load(),
			"last_activity":          d.server.LastActive().Format(time.RFC3339),
			"idle_timeout_remaining": func() interface{} {
				if d.server.idleTimeout == 0 {
					return "disabled"
				}
				return d.server.idleTimeout - time.Since(d.server.LastActive())
			}(),
			"mode":                   "daemon",
		}

		// Include circuit breaker state
		cbState := d.cb.State()
		status["cb_state"] = string(cbState)
		status["cb_failures"] = d.cb.Failures()

		return status, nil
	})

	d.server.Register("daemon.shutdown", func(params json.RawMessage) (interface{}, error) {
		whatsapp.SafeGo(func() {
			time.Sleep(100 * time.Millisecond)
			d.server.Shutdown()
		})
		return map[string]string{"status": "shutting_down"}, nil
	})

	// Chat operations (read from local store)
	d.server.Register("chat.list", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			Limit int `json:"limit"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		chats, err := d.store.GetChats(p.Limit)
		if err != nil {
			return nil, err
		}
		// Privacy: filter out none-level chats
		filtered := make([]*msgstore.Chat, 0, len(chats))
		for _, c := range chats {
			if d.privacy.AllowRead(c.JID) {
				filtered = append(filtered, c)
			}
		}
		return filtered, nil
	})

	d.server.Register("chat.messages", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			JID    string `json:"jid"`
			Limit  int    `json:"limit"`
			Before int64  `json:"before"`
			Since  string `json:"since"`
			Until  string `json:"until"`
			Search string `json:"search"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		if p.JID == "" {
			return nil, fmt.Errorf("jid is required")
		}

		// Privacy: block access to none-level chats
		if !d.privacy.AllowRead(p.JID) {
			return nil, fmt.Errorf("access denied: chat %s is restricted by privacy constraints", p.JID)
		}

		filter := msgstore.MessageFilter{
			Before: p.Before,
			Search: p.Search,
		}

		// Parse RFC3339 since/until to Unix timestamps
		if p.Since != "" {
			t, err := time.Parse(time.RFC3339, p.Since)
			if err != nil {
				return nil, fmt.Errorf("invalid since format (use RFC3339): %w", err)
			}
			filter.After = t.Unix()
		}
		if p.Until != "" {
			t, err := time.Parse(time.RFC3339, p.Until)
			if err != nil {
				return nil, fmt.Errorf("invalid until format (use RFC3339): %w", err)
			}
			filter.Until = t.Unix()
		}

		return d.store.GetMessages(p.JID, p.Limit, filter)
	})

	d.server.Register("chat.unread", func(params json.RawMessage) (interface{}, error) {
		return d.store.GetUnreadChats()
	})

	d.server.Register("chat.read", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			JID string `json:"jid"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		if p.JID == "" {
			return nil, fmt.Errorf("jid is required")
		}
		return map[string]string{"status": "ok"}, d.store.MarkChatRead(p.JID)
	})

	// Chat state management (app state mutations via WhatsApp)
	d.server.Register("chat.archive", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			JID     string `json:"jid"`
			Archive bool   `json:"archive"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		if p.JID == "" {
			return nil, fmt.Errorf("jid is required")
		}
		// Get last message for archive context
		var lastMsgTs int64
		var lastMsgID string
		if lastMsg, err := d.store.GetLastMessage(p.JID); err == nil && lastMsg != nil {
			lastMsgTs = lastMsg.Timestamp
			lastMsgID = lastMsg.ID
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := d.wa.ArchiveChat(ctx, p.JID, p.Archive, lastMsgTs, lastMsgID); err != nil {
			return nil, fmt.Errorf("archive operation failed: %w", err)
		}
		// Update local store
		if chat, err := d.store.GetChatByJID(p.JID); err == nil && chat != nil {
			chat.Archived = p.Archive
			if p.Archive {
				chat.Pinned = false // WhatsApp auto-unpins on archive
			}
			_ = d.store.UpsertChat(chat)
		}
		action := "archived"
		if !p.Archive {
			action = "unarchived"
		}
		return map[string]string{"status": action, "jid": p.JID}, nil
	})

	d.server.Register("chat.pin", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			JID string `json:"jid"`
			Pin bool   `json:"pin"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		if p.JID == "" {
			return nil, fmt.Errorf("jid is required")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := d.wa.PinChat(ctx, p.JID, p.Pin); err != nil {
			return nil, fmt.Errorf("pin operation failed: %w", err)
		}
		// Update local store
		if chat, err := d.store.GetChatByJID(p.JID); err == nil && chat != nil {
			chat.Pinned = p.Pin
			_ = d.store.UpsertChat(chat)
		}
		action := "pinned"
		if !p.Pin {
			action = "unpinned"
		}
		return map[string]string{"status": action, "jid": p.JID}, nil
	})

	d.server.Register("chat.mute", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			JID      string `json:"jid"`
			Mute     bool   `json:"mute"`
			Duration string `json:"duration"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		if p.JID == "" {
			return nil, fmt.Errorf("jid is required")
		}
		var duration time.Duration
		if p.Duration != "" {
			var err error
			duration, err = time.ParseDuration(p.Duration)
			if err != nil {
				return nil, fmt.Errorf("invalid duration format: %w", err)
			}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := d.wa.MuteChat(ctx, p.JID, p.Mute, duration); err != nil {
			return nil, fmt.Errorf("mute operation failed: %w", err)
		}
		// Update local store
		if chat, err := d.store.GetChatByJID(p.JID); err == nil && chat != nil {
			if p.Mute && duration > 0 {
				chat.MutedUntil = time.Now().Add(duration).Unix()
			} else if p.Mute {
				chat.MutedUntil = -1 // muted forever
			} else {
				chat.MutedUntil = 0
			}
			_ = d.store.UpsertChat(chat)
		}
		action := "muted"
		if !p.Mute {
			action = "unmuted"
		}
		return map[string]string{"status": action, "jid": p.JID}, nil
	})

	d.server.Register("chat.mark-read", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			JID string `json:"jid"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		if p.JID == "" {
			return nil, fmt.Errorf("jid is required")
		}
		// Get last message for read context
		var msgIDs []string
		var lastMsgTs int64
		if lastMsg, err := d.store.GetLastMessage(p.JID); err == nil && lastMsg != nil {
			msgIDs = []string{lastMsg.ID}
			lastMsgTs = lastMsg.Timestamp
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := d.wa.MarkChatRead(ctx, p.JID, msgIDs, lastMsgTs); err != nil {
			return nil, fmt.Errorf("mark-read failed: %w", err)
		}
		// Update local store
		_ = d.store.MarkChatRead(p.JID)
		return map[string]string{"status": "read", "jid": p.JID}, nil
	})

	d.server.Register("chat.search", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			Query string `json:"query"`
			Limit int    `json:"limit"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		if p.Query == "" {
			return nil, fmt.Errorf("query is required")
		}
		msgs, err := d.store.SearchMessages(p.Query, p.Limit)
		if err != nil {
			return nil, err
		}
		// Privacy: filter out messages from none-level chats
		filtered := make([]*msgstore.Message, 0, len(msgs))
		for _, m := range msgs {
			if d.privacy.AllowRead(m.ChatJID) {
				filtered = append(filtered, m)
			}
		}
		return filtered, nil
	})

	// Export operations (streaming via cursor pagination)
	d.server.Register("chat.export", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			JID   string `json:"jid"`
			Limit int    `json:"limit"`
			After int64  `json:"after"`
			Since string `json:"since"`
			Until string `json:"until"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		if p.JID == "" {
			return nil, fmt.Errorf("jid is required")
		}
		if !d.privacy.AllowRead(p.JID) {
			return nil, fmt.Errorf("access denied: chat %s is restricted by privacy constraints", p.JID)
		}

		filter := msgstore.MessageFilter{
			After: p.After,
		}
		if p.Since != "" {
			t, err := time.Parse(time.RFC3339, p.Since)
			if err != nil {
				return nil, fmt.Errorf("invalid since format (use RFC3339): %w", err)
			}
			if filter.After == 0 || t.Unix() > filter.After {
				filter.After = t.Unix()
			}
		}
		if p.Until != "" {
			t, err := time.Parse(time.RFC3339, p.Until)
			if err != nil {
				return nil, fmt.Errorf("invalid until format (use RFC3339): %w", err)
			}
			filter.Until = t.Unix()
		}

		return d.store.GetMessagesAsc(p.JID, p.Limit, filter)
	})

	d.server.Register("chat.export.count", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			JID   string `json:"jid"`
			Since string `json:"since"`
			Until string `json:"until"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		if p.JID == "" {
			return nil, fmt.Errorf("jid is required")
		}
		if !d.privacy.AllowRead(p.JID) {
			return nil, fmt.Errorf("access denied: chat %s is restricted by privacy constraints", p.JID)
		}

		filter := msgstore.MessageFilter{}
		if p.Since != "" {
			t, err := time.Parse(time.RFC3339, p.Since)
			if err != nil {
				return nil, fmt.Errorf("invalid since format (use RFC3339): %w", err)
			}
			filter.After = t.Unix()
		}
		if p.Until != "" {
			t, err := time.Parse(time.RFC3339, p.Until)
			if err != nil {
				return nil, fmt.Errorf("invalid until format (use RFC3339): %w", err)
			}
			filter.Until = t.Unix()
		}

		count, err := d.store.CountMessages(p.JID, filter)
		if err != nil {
			return nil, err
		}
		return map[string]interface{}{"count": count}, nil
	})

	d.server.Register("chat.export.info", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			JID string `json:"jid"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		if p.JID == "" {
			return nil, fmt.Errorf("jid is required")
		}
		chat, err := d.store.GetChatByJID(p.JID)
		if err != nil {
			return nil, err
		}
		if chat == nil {
			return nil, fmt.Errorf("chat not found: %s", p.JID)
		}
		return chat, nil
	})

	d.server.Register("chat.export.resolve-name", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			JID string `json:"jid"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		return map[string]string{"name": d.store.GetContactName(p.JID)}, nil
	})

	// Contact operations
	d.server.Register("contact.list", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			Limit int `json:"limit"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		contacts, err := d.store.GetContacts(p.Limit)
		if err != nil {
			return nil, err
		}
		// Privacy: filter out none-level contacts
		filtered := make([]*msgstore.Contact, 0, len(contacts))
		for _, c := range contacts {
			if d.privacy.AllowRead(c.JID) {
				filtered = append(filtered, c)
			}
		}
		return filtered, nil
	})

	d.server.Register("contact.search", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			Query string `json:"query"`
			Limit int    `json:"limit"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		if p.Query == "" {
			return nil, fmt.Errorf("query is required")
		}
		contacts, err := d.store.SearchContacts(p.Query, p.Limit)
		if err != nil {
			return nil, err
		}
		// Privacy: filter out none-level contacts
		filtered := make([]*msgstore.Contact, 0, len(contacts))
		for _, c := range contacts {
			if d.privacy.AllowRead(c.JID) {
				filtered = append(filtered, c)
			}
		}
		return filtered, nil
	})

	// Rate limiter state path (shared between CLI and daemon)
	statePath := filepath.Join(d.paths.ConfigDir, "state.json")

	// Send operations (via WhatsApp) — rate limited at daemon level
	d.server.Register("send.text", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			To         string `json:"to"`
			Message    string `json:"message"`
			ReplyTo    string `json:"reply_to"`
			NoPresence bool   `json:"no_presence"`
			NoPreview  bool   `json:"no_preview"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		if p.To == "" || p.Message == "" {
			return nil, fmt.Errorf("'to' and 'message' are required")
		}
		if err := safety.ValidatePhone(p.To); err != nil {
			return nil, fmt.Errorf("invalid phone: %w", err)
		}

		// Privacy constraint check
		if !d.privacy.AllowWrite(p.To) {
			return nil, fmt.Errorf("send blocked: recipient %s has privacy level '%s'", p.To, d.privacy.Resolve(p.To))
		}

		// Rate limit check (authoritative — daemon is the gate)
		if err := safety.CheckAndRecordSend(statePath, p.To); err != nil {
			return nil, err
		}

		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()

		// Presence simulation (anti-ban measure)
		if d.autoPresence && !p.NoPresence {
			if err := whatsapp.SimulatePresence(ctx, d.wa, p.To, len(p.Message)); err != nil {
				slog.Warn("presence simulation failed", "error", err)
			}
		}

		// Link preview: fetch OGP data if URL found and previews enabled
		var preview *whatsapp.LinkPreview
		if d.autoLinkPreview && !p.NoPreview {
			if rawURL := whatsapp.ExtractFirstURL(p.Message); rawURL != "" {
				// Check cache first
				if cached, err := d.store.GetCachedPreview(rawURL); err == nil && cached != nil {
					preview = &whatsapp.LinkPreview{
						URL:         cached.URL,
						Title:       cached.Title,
						Description: cached.Description,
						Thumbnail:   cached.Thumbnail,
					}
				} else {
					// Fetch with 5s timeout
					if fetched, err := whatsapp.FetchLinkPreview(ctx, rawURL, 5*time.Second); err == nil {
						preview = fetched
						_ = d.store.SavePreviewCache(rawURL, fetched.Title, fetched.Description, fetched.Thumbnail)
					} else {
						slog.Debug("link preview fetch failed, sending without preview", "url", rawURL, "error", err)
					}
				}
			}
		}

		result, err := d.wa.SendTextWithPreview(ctx, p.To, p.Message, p.ReplyTo, preview)

		// Finish presence after send
		if d.autoPresence && !p.NoPresence {
			whatsapp.FinishPresence(ctx, d.wa, p.To)
		}

		// Persist outbound message to local store
		if err == nil && result.MessageID != "" {
			now := time.Now().Unix()
			isGroup := strings.HasSuffix(p.To, "@g.us")
			// Ensure chat row exists (FK requirement)
			chat := &msgstore.Chat{
				JID:              p.To,
				IsGroup:          isGroup,
				LastMsgTimestamp: now,
				LastMsgPreview:   truncatePreview(p.Message),
			}
			_ = d.store.UpsertChat(chat)

			msg := &msgstore.Message{
				ID:        result.MessageID,
				ChatJID:   p.To,
				SenderJID: d.wa.GetOwnJID(),
				Timestamp: now,
				Type:      "text",
				Text:      p.Message,
				IsFromMe:  true,
				ReplyTo:   p.ReplyTo,
			}
			if saveErr := d.store.SaveMessage(msg); saveErr != nil {
				slog.Error("failed to save outbound message", "id", result.MessageID, "error", saveErr)
			}
		}

		return result, err
		})

	d.server.Register("send.image", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			To         string `json:"to"`
			File       string `json:"file"`
			Caption    string `json:"caption"`
			NoPresence bool   `json:"no_presence"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		if p.To == "" || p.File == "" {
			return nil, fmt.Errorf("'to' and 'file' are required")
		}
		if err := safety.ValidatePhone(p.To); err != nil {
			return nil, fmt.Errorf("invalid phone: %w", err)
		}
		if err := safety.ValidateFilePath(p.File); err != nil {
			return nil, fmt.Errorf("invalid file path: %w", err)
		}

		// Privacy constraint check
		if !d.privacy.AllowWrite(p.To) {
			return nil, fmt.Errorf("send blocked: recipient %s has privacy level '%s'", p.To, d.privacy.Resolve(p.To))
		}

		if err := safety.CheckAndRecordSend(statePath, p.To); err != nil {
			return nil, err
		}

		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()

		// Presence simulation
		if d.autoPresence && !p.NoPresence {
			if err := whatsapp.SimulatePresence(ctx, d.wa, p.To, 50); err != nil {
				slog.Warn("presence simulation failed", "error", err)
			}
		}

		result, err := d.wa.SendImage(ctx, p.To, p.File, p.Caption)

		if d.autoPresence && !p.NoPresence {
			whatsapp.FinishPresence(ctx, d.wa, p.To)
		}

		// Persist outbound message to local store
		if err == nil && result.MessageID != "" {
			now := time.Now().Unix()
			isGroup := strings.HasSuffix(p.To, "@g.us")
			chat := &msgstore.Chat{
				JID:              p.To,
				IsGroup:          isGroup,
				LastMsgTimestamp: now,
				LastMsgPreview:   truncatePreview(p.Caption),
			}
			_ = d.store.UpsertChat(chat)

			msg := &msgstore.Message{
				ID:        result.MessageID,
				ChatJID:   p.To,
				SenderJID: d.wa.GetOwnJID(),
				Timestamp: now,
				Type:      "image",
				Text:      p.Caption,
				IsFromMe:  true,
			}
			if saveErr := d.store.SaveMessage(msg); saveErr != nil {
				slog.Error("failed to save outbound image message", "id", result.MessageID, "error", saveErr)
			}
		}

		return result, err
})

	d.server.Register("send.file", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			To         string `json:"to"`
			File       string `json:"file"`
			NoPresence bool   `json:"no_presence"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		if p.To == "" || p.File == "" {
			return nil, fmt.Errorf("'to' and 'file' are required")
		}
		if err := safety.ValidatePhone(p.To); err != nil {
			return nil, fmt.Errorf("invalid phone: %w", err)
		}
		if err := safety.ValidateFilePath(p.File); err != nil {
			return nil, fmt.Errorf("invalid file path: %w", err)
		}

		// Privacy constraint check
		if !d.privacy.AllowWrite(p.To) {
			return nil, fmt.Errorf("send blocked: recipient %s has privacy level '%s'", p.To, d.privacy.Resolve(p.To))
		}

		if err := safety.CheckAndRecordSend(statePath, p.To); err != nil {
			return nil, err
		}

		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()

		// Presence simulation
		if d.autoPresence && !p.NoPresence {
			if err := whatsapp.SimulatePresence(ctx, d.wa, p.To, 50); err != nil {
				slog.Warn("presence simulation failed", "error", err)
			}
		}

		result, err := d.wa.SendFile(ctx, p.To, p.File)

		if d.autoPresence && !p.NoPresence {
			whatsapp.FinishPresence(ctx, d.wa, p.To)
		}

		// Persist outbound message to local store
		if err == nil && result.MessageID != "" {
			now := time.Now().Unix()
			isGroup := strings.HasSuffix(p.To, "@g.us")
			chat := &msgstore.Chat{
				JID:              p.To,
				IsGroup:          isGroup,
				LastMsgTimestamp: now,
				LastMsgPreview:   truncatePreview(filepath.Base(p.File)),
			}
			_ = d.store.UpsertChat(chat)

			msg := &msgstore.Message{
				ID:        result.MessageID,
				ChatJID:   p.To,
				SenderJID: d.wa.GetOwnJID(),
				Timestamp: now,
				Type:      "file",
				Text:      filepath.Base(p.File),
				IsFromMe:  true,
			}
			if saveErr := d.store.SaveMessage(msg); saveErr != nil {
				slog.Error("failed to save outbound file message", "id", result.MessageID, "error", saveErr)
			}
		}

		return result, err
})

	// Safety: rate limit status query
	d.server.Register("safety.rate-status", func(params json.RawMessage) (interface{}, error) {
		return safety.GetRateStatus(statePath)
	})

	d.server.Register("device.status", func(params json.RawMessage) (interface{}, error) {
		return map[string]interface{}{
			"connected":     d.wa.IsConnected(),
			"logged_in":     d.wa.IsLoggedIn(),
			"needs_pairing": d.wa.NeedsPairing(),
		}, nil
	})

	// Group operations (via WhatsApp)
	d.server.Register("group.list", func(params json.RawMessage) (interface{}, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		groups, err := d.wa.GetJoinedGroups(ctx)
		if err != nil {
			return nil, err
		}

		// Enrich with last_activity from msgstore
		chats, _ := d.store.GetChats(0)
		chatMap := make(map[string]int64, len(chats))
		for _, c := range chats {
			if c.IsGroup && c.LastMsgTimestamp > 0 {
				chatMap[c.JID] = c.LastMsgTimestamp
			}
		}
		for i := range groups {
			if ts, ok := chatMap[groups[i].JID]; ok {
				groups[i].LastActivity = time.Unix(ts, 0).UTC().Format(time.RFC3339)
			}
		}

		return groups, nil
	})

	d.server.Register("group.subgroups", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			JID string `json:"jid"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		if p.JID == "" {
			return nil, fmt.Errorf("'jid' is required (community JID)")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		return d.wa.GetSubGroups(ctx, p.JID)
	})

	d.server.Register("group.info", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			JID string `json:"jid"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		if p.JID == "" {
			return nil, fmt.Errorf("'jid' is required")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		return d.wa.GetGroupInfo(ctx, p.JID)
	})

	d.server.Register("group.create", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			Name         string   `json:"name"`
			Participants []string `json:"participants"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		if p.Name == "" {
			return nil, fmt.Errorf("'name' is required")
		}
		if err := safety.CheckAndRecordGroupOp(statePath, "group_create"); err != nil {
			return nil, err
		}

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		return d.wa.CreateGroup(ctx, p.Name, p.Participants)
	})

	d.server.Register("group.leave", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			JID string `json:"jid"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		if p.JID == "" {
			return nil, fmt.Errorf("'jid' is required")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		return nil, d.wa.LeaveGroup(ctx, p.JID)
	})

	d.server.Register("group.inviteLink", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			JID   string `json:"jid"`
			Reset bool   `json:"reset"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		if p.JID == "" {
			return nil, fmt.Errorf("'jid' is required")
		}
		timeout := 15 * time.Second
		if p.Reset {
			timeout = 30 * time.Second
		}
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		link, err := d.wa.GetGroupInviteLink(ctx, p.JID, p.Reset)
		if err != nil {
			return nil, err
		}
		return map[string]string{"link": link}, nil
	})

	d.server.Register("group.join", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			Code string `json:"code"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		if p.Code == "" {
			return nil, fmt.Errorf("'code' is required")
		}

		if err := safety.CheckAndRecordGroupOp(statePath, "group_join"); err != nil {
			return nil, err
		}

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		jid, err := d.wa.JoinGroupWithLink(ctx, p.Code)
		if err != nil {
			return nil, err
		}
		return map[string]string{"jid": jid}, nil
	})

	d.server.Register("group.infoFromLink", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			Code string `json:"code"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		if p.Code == "" {
			return nil, fmt.Errorf("'code' is required")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		return d.wa.GetGroupInfoFromLink(ctx, p.Code)
	})

	// Channel/Newsletter operations
	d.server.Register("channel.list", func(params json.RawMessage) (interface{}, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		return d.wa.GetSubscribedChannels(ctx)
	})

	d.server.Register("channel.messages", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			JID   string `json:"jid"`
			Limit int    `json:"limit"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		if p.JID == "" {
			return nil, fmt.Errorf("jid is required")
		}
		if p.Limit <= 0 {
			p.Limit = 25
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		return d.wa.GetChannelMessages(ctx, p.JID, p.Limit)
	})

	d.server.Register("channel.subscribe", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			InviteLink string `json:"invite_link"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		if p.InviteLink == "" {
			return nil, fmt.Errorf("invite_link is required")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		return d.wa.SubscribeChannel(ctx, p.InviteLink)
	})

	d.server.Register("channel.unsubscribe", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			JID string `json:"jid"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		if p.JID == "" {
			return nil, fmt.Errorf("jid is required")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := d.wa.UnsubscribeChannel(ctx, p.JID); err != nil {
			return nil, err
		}
		return map[string]string{"status": "unsubscribed", "jid": p.JID}, nil
	})

	// Send voice note (PTT)
	d.server.Register("send.voice", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			To         string `json:"to"`
			File       string `json:"file"`
			NoPresence bool   `json:"no_presence"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		if p.To == "" || p.File == "" {
			return nil, fmt.Errorf("'to' and 'file' are required")
		}
		if err := safety.ValidatePhone(p.To); err != nil {
			return nil, fmt.Errorf("invalid phone: %w", err)
		}
		if err := safety.ValidateFilePath(p.File); err != nil {
			return nil, fmt.Errorf("invalid file path: %w", err)
		}

		if !d.privacy.AllowWrite(p.To) {
			return nil, fmt.Errorf("send blocked: recipient %s has privacy level '%s'", p.To, d.privacy.Resolve(p.To))
		}

		if err := safety.CheckAndRecordSend(statePath, p.To); err != nil {
			return nil, err
		}

		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()

		if d.autoPresence && !p.NoPresence {
			if err := whatsapp.SimulatePresence(ctx, d.wa, p.To, 50); err != nil {
				slog.Warn("presence simulation failed", "error", err)
			}
		}

		result, err := d.wa.SendVoice(ctx, p.To, p.File)

		if d.autoPresence && !p.NoPresence {
			whatsapp.FinishPresence(ctx, d.wa, p.To)
		}

		return result, err
	})

	// Send reaction to a message
	d.server.Register("send.reaction", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			ChatJID   string `json:"chat_jid"`
			MessageID string `json:"message_id"`
			SenderJID string `json:"sender_jid"`
			Emoji     string `json:"emoji"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		if p.ChatJID == "" || p.MessageID == "" {
			return nil, fmt.Errorf("'chat_jid' and 'message_id' are required")
		}

		// Privacy constraint check
		if !d.privacy.AllowWrite(p.ChatJID) {
			return nil, fmt.Errorf("send blocked: chat %s has privacy level '%s'", p.ChatJID, d.privacy.Resolve(p.ChatJID))
		}

		// Rate limit check (reactions count as sends)
		if err := safety.CheckAndRecordSend(statePath, p.ChatJID); err != nil {
			return nil, err
		}

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		result, err := d.wa.SendReaction(ctx, p.ChatJID, p.MessageID, p.SenderJID, p.Emoji)
		return result, err
	})

	// Edit a sent message
	d.server.Register("send.edit", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			ChatJID   string `json:"chat_jid"`
			MessageID string `json:"message_id"`
			NewText   string `json:"new_text"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		if p.ChatJID == "" || p.MessageID == "" || p.NewText == "" {
			return nil, fmt.Errorf("'chat_jid', 'message_id', and 'new_text' are required")
		}
		if !d.privacy.AllowWrite(p.ChatJID) {
			return nil, fmt.Errorf("edit blocked: chat %s has privacy level '%s'", p.ChatJID, d.privacy.Resolve(p.ChatJID))
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		return d.wa.EditMessage(ctx, p.ChatJID, p.MessageID, p.NewText)
	})

	// Delete (revoke for everyone) a sent message
	d.server.Register("send.delete", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			ChatJID   string `json:"chat_jid"`
			MessageID string `json:"message_id"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		if p.ChatJID == "" || p.MessageID == "" {
			return nil, fmt.Errorf("'chat_jid' and 'message_id' are required")
		}
		if !d.privacy.AllowWrite(p.ChatJID) {
			return nil, fmt.Errorf("delete blocked: chat %s has privacy level '%s'", p.ChatJID, d.privacy.Resolve(p.ChatJID))
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		return d.wa.RevokeMessage(ctx, p.ChatJID, p.MessageID)
	})

	// Forward message
	d.server.Register("send.forward", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			From      string `json:"from"`
			MessageID string `json:"message_id"`
			To        string `json:"to"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		if p.From == "" || p.MessageID == "" || p.To == "" {
			return nil, fmt.Errorf("'from', 'message_id', and 'to' are required")
		}

		// Privacy: check read on source, write on target
		if !d.privacy.AllowRead(p.From) {
			return nil, fmt.Errorf("forward blocked: source chat %s is restricted by privacy constraints", p.From)
		}
		if !d.privacy.AllowWrite(p.To) {
			return nil, fmt.Errorf("forward blocked: target %s has privacy level '%s'", p.To, d.privacy.Resolve(p.To))
		}

		// Rate limit (forwards count as sends)
		if err := safety.CheckAndRecordSend(statePath, p.To); err != nil {
			return nil, err
		}

		// Retrieve raw proto from msgstore
		rawProto, err := d.store.GetMessageRawJSON(p.From, p.MessageID)
		if err != nil {
			return nil, fmt.Errorf("failed to retrieve message: %w", err)
		}

		// Deserialize proto
		var originalMsg waE2E.Message
		if err := proto.Unmarshal([]byte(rawProto), &originalMsg); err != nil {
			return nil, fmt.Errorf("failed to deserialize message proto: %w", err)
		}

		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()

		return d.wa.ForwardMessage(ctx, p.To, &originalMsg)
	})

	// Media download operations
	d.server.Register("media.download", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			ChatJID   string `json:"chat_jid"`
			MessageID string `json:"message_id"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		if p.ChatJID == "" || p.MessageID == "" {
			return nil, fmt.Errorf("'chat_jid' and 'message_id' are required")
		}
		if !d.privacy.AllowRead(p.ChatJID) {
			return nil, fmt.Errorf("access denied: chat %s is restricted by privacy constraints", p.ChatJID)
		}

		// Get raw proto from msgstore
		rawProto, err := d.store.GetMessageRawJSON(p.ChatJID, p.MessageID)
		if err != nil {
			return nil, fmt.Errorf("failed to retrieve message: %w", err)
		}

		var msg waE2E.Message
		if err := proto.Unmarshal([]byte(rawProto), &msg); err != nil {
			return nil, fmt.Errorf("failed to deserialize message proto: %w", err)
		}

		ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
		defer cancel()

		data, info, err := d.wa.DownloadMedia(ctx, &msg)
		if err != nil {
			return nil, fmt.Errorf("download failed: %w", err)
		}

		fileName := whatsapp.SuggestFileName(info, p.MessageID)

		return map[string]interface{}{
			"data":      base64Encode(data),
			"file_name": fileName,
			"mime_type": info.MimeType,
			"type":      info.Type,
			"size":      len(data),
		}, nil
	})

	d.server.Register("media.list", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			ChatJID string `json:"chat_jid"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		if p.ChatJID == "" {
			return nil, fmt.Errorf("'chat_jid' is required")
		}
		if !d.privacy.AllowRead(p.ChatJID) {
			return nil, fmt.Errorf("access denied: chat %s is restricted by privacy constraints", p.ChatJID)
		}

		// Get messages with media types
		msgs, err := d.store.GetMediaMessages(p.ChatJID)
		if err != nil {
			return nil, err
		}

		var mediaList []map[string]interface{}
		for _, m := range msgs {
			if m.RawJSON == "" {
				continue
			}
			var msg waE2E.Message
			if err := proto.Unmarshal([]byte(m.RawJSON), &msg); err != nil {
				continue
			}
			info := whatsapp.ExtractMediaInfo(&msg)
			if info == nil {
				continue
			}
			fileName := whatsapp.SuggestFileName(info, m.ID)
			mediaList = append(mediaList, map[string]interface{}{
				"message_id": m.ID,
				"type":       info.Type,
				"mime_type":  info.MimeType,
				"file_name":  fileName,
				"file_size":  info.FileSize,
				"timestamp":  m.Timestamp,
			})
		}

		return mediaList, nil
	})

	// Sync operations
	d.server.Register("sync.history", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			Full bool `json:"full"`
		}
		if params != nil {
			_ = json.Unmarshal(params, &p)
		}

		// Get message count before sync for comparison
		statsBefore, _ := d.store.GetSyncStats()
		msgsBefore, _ := statsBefore["total_messages"].(int64)

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		// Reconnect to trigger history sync
		if err := d.wa.Reconnect(ctx); err != nil {
			return nil, fmt.Errorf("reconnection failed: %w", err)
		}

		syncType := "recent"
		if p.Full {
			syncType = "full"
		}

		return map[string]interface{}{
			"status":          "sync_requested",
			"type":            syncType,
			"messages_before": msgsBefore,
			"note":            "History sync runs asynchronously. Check 'gowa sync status' for progress.",
		}, nil
	})

	d.server.Register("sync.status", func(params json.RawMessage) (interface{}, error) {
		stats, err := d.store.GetSyncStats()
		if err != nil {
			return nil, err
		}
		stats["daemon_uptime_seconds"] = int(time.Since(d.started).Seconds())
		stats["whatsapp_connected"] = d.wa.IsConnected()
		return stats, nil
	})

	// check.number — verify if a phone number is on WhatsApp
	d.server.Register("check.number", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			Phone string `json:"phone"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		if p.Phone == "" {
			return nil, fmt.Errorf("'phone' is required")
		}
		if err := safety.ValidatePhone(p.Phone); err != nil {
			return nil, fmt.Errorf("invalid phone: %w", err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		resp, err := d.wa.UnderlyingClient().IsOnWhatsApp(ctx, []string{"+" + p.Phone})
		if err != nil {
			return nil, fmt.Errorf("checking number: %w", err)
		}
		if len(resp) == 0 {
			return map[string]interface{}{
				"phone":         p.Phone,
				"on_whatsapp":   false,
				"jid":           "",
			}, nil
		}
		return map[string]interface{}{
			"phone":       p.Phone,
			"on_whatsapp": resp[0].IsIn,
			"jid":         resp[0].JID.String(),
		}, nil
	})

	// daemon.context — aggregated state dump (reuses context logic)
	d.server.Register("daemon.context", func(params json.RawMessage) (interface{}, error) {
		result := map[string]interface{}{
			"daemon": map[string]interface{}{
				"running":            true,
				"pid":                os.Getpid(),
				"uptime_seconds":     int(time.Since(d.started).Seconds()),
				"whatsapp_connected": d.wa.IsConnected(),
				"connection_status":  d.connStatus.Load(),
			},
			"device": map[string]interface{}{
				"connected":     d.wa.IsConnected(),
				"logged_in":     d.wa.IsLoggedIn(),
				"needs_pairing": d.wa.NeedsPairing(),
			},
		}

		// Rate limit status
		rateStatus, err := safety.GetRateStatus(filepath.Join(d.paths.ConfigDir, "state.json"))
		if err == nil {
			result["rate_limit"] = rateStatus
		}

		// Chat/contact/group counts
		if chats, err := d.store.GetChats(0); err == nil {
			result["chat_count"] = len(chats)
		}
		if contacts, err := d.store.GetContacts(0); err == nil {
			result["contact_count"] = len(contacts)
		}

		return result, nil
	})

	// privacy.check — return privacy level for a JID
	d.server.Register("privacy.check", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			JID string `json:"jid"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		if p.JID == "" {
			return nil, fmt.Errorf("'jid' is required")
		}
		level := d.privacy.Resolve(p.JID)
		return map[string]interface{}{
			"jid":         p.JID,
			"level":       string(level),
			"allow_read":  d.privacy.AllowRead(p.JID),
			"allow_write": d.privacy.AllowWrite(p.JID),
		}, nil
	})
}
