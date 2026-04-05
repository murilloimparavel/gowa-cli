package daemon

import (
	"encoding/json"
	"io"
	"os"
	"strings"
	"sync"
	"time"
)

// Event types for NDJSON lifecycle events.
const (
	EventConnected       = "connected"
	EventDisconnected    = "disconnected"
	EventMessageReceived = "message.received"
	EventMessageSent     = "message.sent"
	EventPresenceUpdate  = "presence.update"
	EventGroupUpdate     = "group.update"
	EventQRScanned       = "qr.scanned"
	EventLoggedOut       = "logged_out"
	EventRateLimited     = "rate_limited"
	EventError           = "error"
)

// Event represents a single NDJSON lifecycle event.
type Event struct {
	Type      string      `json:"type"`
	Timestamp string      `json:"timestamp"`
	Data      interface{} `json:"data,omitempty"`
}

// EventWriter writes NDJSON events to one or more writers.
type EventWriter struct {
	mu      sync.Mutex
	writers []io.Writer
	filter  map[string]bool // nil = all events
}

// NewEventWriter creates an event writer with optional type filter.
// If filterTypes is empty, all events are emitted.
func NewEventWriter(filterTypes []string) *EventWriter {
	ew := &EventWriter{}
	if len(filterTypes) > 0 {
		ew.filter = make(map[string]bool, len(filterTypes))
		for _, t := range filterTypes {
			ew.filter[t] = true
		}
	}
	return ew
}

// AddWriter adds a writer (stderr, file, etc.) to receive events.
func (ew *EventWriter) AddWriter(w io.Writer) {
	ew.mu.Lock()
	defer ew.mu.Unlock()
	ew.writers = append(ew.writers, w)
}

// Emit writes an event to all registered writers.
// Fire-and-forget: errors are silently ignored.
func (ew *EventWriter) Emit(eventType string, data interface{}) {
	if !ew.shouldEmit(eventType) {
		return
	}

	evt := Event{
		Type:      eventType,
		Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
		Data:      data,
	}

	line, err := json.Marshal(evt)
	if err != nil {
		return
	}
	line = append(line, '\n')

	ew.mu.Lock()
	defer ew.mu.Unlock()
	for _, w := range ew.writers {
		_, _ = w.Write(line)
	}
}

// shouldEmit returns true if the event type passes the filter.
// Supports prefix matching: "message.*" matches "message.received", "message.sent".
func (ew *EventWriter) shouldEmit(eventType string) bool {
	if ew.filter == nil {
		return true
	}
	// Exact match
	if ew.filter[eventType] {
		return true
	}
	// Prefix match (e.g., "message" matches "message.received")
	for f := range ew.filter {
		if strings.HasSuffix(f, "*") && strings.HasPrefix(eventType, f[:len(f)-1]) {
			return true
		}
		if strings.HasSuffix(f, ".") && strings.HasPrefix(eventType, f) {
			return true
		}
	}
	return false
}

// ParseEventFilter parses a comma-separated event filter string.
func ParseEventFilter(filter string) []string {
	if filter == "" {
		return nil
	}
	parts := strings.Split(filter, ",")
	var result []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}

// OpenEventLogFile opens the events log file for appending.
func OpenEventLogFile(paths *Paths) (*os.File, error) {
	eventLogPath := paths.Log + ".events"
	return os.OpenFile(eventLogPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
}
