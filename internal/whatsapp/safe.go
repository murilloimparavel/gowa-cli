package whatsapp

import (
	"log/slog"
	"runtime/debug"
)

// safeGo runs fn in a goroutine with panic recovery.
// Prevents whatsmeow event handler panics (e.g., issue #964 nil SenderChainKey)
// from crashing the entire process.
func safeGo(fn func()) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				slog.Error("panic recovered in goroutine",
					"panic", r,
					"stack", string(debug.Stack()),
				)
			}
		}()
		fn()
	}()
}
