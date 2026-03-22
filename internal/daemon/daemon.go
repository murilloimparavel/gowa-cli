package daemon

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/gofrs/flock"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"

	"github.com/murilloimparavel/gowa-cli/internal/msgstore"
	"github.com/murilloimparavel/gowa-cli/internal/whatsapp"
)

// Daemon manages the WhatsApp connection daemon.
type Daemon struct {
	paths   *Paths
	lock    *flock.Flock
	server  *Server
	wa      *whatsapp.WaClient
	store   *msgstore.MsgStore
	started time.Time
}

// Start spawns the daemon as a background process.
func Start(paths *Paths) (int, error) {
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
	os.MkdirAll(filepath.Dir(paths.Log), 0700)

	// Open log file
	logFile, err := os.OpenFile(paths.Log, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return 0, fmt.Errorf("opening log file: %w", err)
	}

	// Spawn daemon process
	exe, err := os.Executable()
	if err != nil {
		logFile.Close()
		return 0, fmt.Errorf("getting executable path: %w", err)
	}

	cmd := exec.Command(exe, "daemon", "start", "--foreground")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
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

	return pid, nil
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
func RunForeground(paths *Paths, idleTimeout time.Duration) error {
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

	slog.Info("daemon starting", "pid", os.Getpid())

	// Initialize WhatsApp client
	wa, err := whatsapp.NewWaClient(paths.SessionDB, waLog.Stdout("GOWA", "INFO", false))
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

	d := &Daemon{
		paths:   paths,
		lock:    lock,
		server:  server,
		wa:      wa,
		store:   store,
		started: time.Now(),
	}

	// Register RPC handlers
	d.registerHandlers()

	// Register WhatsApp event handlers
	d.registerEventHandlers()

	// Connect to WhatsApp
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := wa.Connect(ctx); err != nil {
		server.Shutdown()
		store.Close()
		wa.Close()
		return err
	}

	slog.Info("daemon started, WhatsApp connected")

	// Handle signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGTERM, syscall.SIGINT)

	// Run server in goroutine
	serverDone := make(chan error, 1)
	go func() {
		serverDone <- server.Serve()
	}()

	// Wait for signal or server shutdown
	select {
	case sig := <-sigChan:
		slog.Info("received signal, shutting down", "signal", sig)
	case err := <-serverDone:
		if err != nil {
			slog.Error("server error", "error", err)
		} else {
			slog.Info("server stopped (idle timeout)")
		}
	}

	// Graceful shutdown
	server.Shutdown()
	wa.Disconnect()
	store.Close()
	os.Remove(paths.Socket)
	os.Remove(paths.Token)
	slog.Info("daemon stopped")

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
	})

	// Handle disconnect
	d.wa.OnDisconnect(func(evt *events.Disconnected) {
		slog.Warn("WhatsApp disconnected")
	})
}

func (d *Daemon) registerHandlers() {
	// Daemon management
	d.server.Register("daemon.ping", func(params json.RawMessage) (interface{}, error) {
		return map[string]string{"status": "ok"}, nil
	})

	d.server.Register("daemon.status", func(params json.RawMessage) (interface{}, error) {
		return map[string]interface{}{
			"running":              true,
			"pid":                  os.Getpid(),
			"uptime_seconds":       int(time.Since(d.started).Seconds()),
			"whatsapp_connected":   d.wa.IsConnected(),
			"last_activity":        d.server.LastActive().Format(time.RFC3339),
			"idle_timeout_remaining": d.server.idleTimeout - time.Since(d.server.LastActive()),
			"mode":                 "daemon",
		}, nil
	})

	d.server.Register("daemon.shutdown", func(params json.RawMessage) (interface{}, error) {
		go func() {
			time.Sleep(100 * time.Millisecond)
			d.server.Shutdown()
		}()
		return map[string]string{"status": "shutting_down"}, nil
	})

	// Chat operations (read from local store)
	d.server.Register("chat.list", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			Limit int `json:"limit"`
		}
		json.Unmarshal(params, &p)
		return d.store.GetChats(p.Limit)
	})

	d.server.Register("chat.messages", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			JID    string `json:"jid"`
			Limit  int    `json:"limit"`
			Before int64  `json:"before"`
		}
		json.Unmarshal(params, &p)
		if p.JID == "" {
			return nil, fmt.Errorf("jid is required")
		}
		return d.store.GetMessages(p.JID, p.Limit, p.Before)
	})

	d.server.Register("chat.unread", func(params json.RawMessage) (interface{}, error) {
		return d.store.GetUnreadChats()
	})

	d.server.Register("chat.read", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			JID string `json:"jid"`
		}
		json.Unmarshal(params, &p)
		if p.JID == "" {
			return nil, fmt.Errorf("jid is required")
		}
		return map[string]string{"status": "ok"}, d.store.MarkChatRead(p.JID)
	})

	d.server.Register("chat.search", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			Query string `json:"query"`
			Limit int    `json:"limit"`
		}
		json.Unmarshal(params, &p)
		if p.Query == "" {
			return nil, fmt.Errorf("query is required")
		}
		return d.store.SearchMessages(p.Query, p.Limit)
	})

	// Contact operations
	d.server.Register("contact.list", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			Limit int `json:"limit"`
		}
		json.Unmarshal(params, &p)
		return d.store.GetContacts(p.Limit)
	})

	d.server.Register("contact.search", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			Query string `json:"query"`
			Limit int    `json:"limit"`
		}
		json.Unmarshal(params, &p)
		if p.Query == "" {
			return nil, fmt.Errorf("query is required")
		}
		return d.store.SearchContacts(p.Query, p.Limit)
	})

	// Send operations (via WhatsApp)
	d.server.Register("send.text", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			To      string `json:"to"`
			Message string `json:"message"`
			ReplyTo string `json:"reply_to"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		if p.To == "" || p.Message == "" {
			return nil, fmt.Errorf("'to' and 'message' are required")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		// Typing indicator before text messages (anti-ban measure)
		if err := d.wa.SendChatPresence(ctx, p.To, true); err == nil {
			time.Sleep(1500 * time.Millisecond) // typing_delay_ms default
			d.wa.SendChatPresence(ctx, p.To, false)
		}

		return d.wa.SendText(ctx, p.To, p.Message, p.ReplyTo)
	})

	d.server.Register("send.image", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			To      string `json:"to"`
			File    string `json:"file"`
			Caption string `json:"caption"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		if p.To == "" || p.File == "" {
			return nil, fmt.Errorf("'to' and 'file' are required")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		return d.wa.SendImage(ctx, p.To, p.File, p.Caption)
	})

	d.server.Register("send.file", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			To   string `json:"to"`
			File string `json:"file"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
		if p.To == "" || p.File == "" {
			return nil, fmt.Errorf("'to' and 'file' are required")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		return d.wa.SendFile(ctx, p.To, p.File)
	})

	d.server.Register("device.status", func(params json.RawMessage) (interface{}, error) {
		return map[string]interface{}{
			"connected":     d.wa.IsConnected(),
			"logged_in":     d.wa.IsLoggedIn(),
			"needs_pairing": d.wa.NeedsPairing(),
		}, nil
	})

	d.server.Register("message.search", func(params json.RawMessage) (interface{}, error) {
		var p struct {
			Query string `json:"query"`
			Limit int    `json:"limit"`
		}
		json.Unmarshal(params, &p)
		if p.Query == "" {
			return nil, fmt.Errorf("query is required")
		}
		return d.store.SearchMessages(p.Query, p.Limit)
	})
}
