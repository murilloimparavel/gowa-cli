package whatsapp

import (
	"log/slog"
	"runtime/debug"
)

// SafeGo runs fn in a goroutine with panic recovery.
// Prevents whatsmeow event handler panics (e.g., issue #964 nil SenderChainKey)
// from crashing the entire process. Exported for use by daemon package.
func SafeGo(fn func()) {
	safeGo(fn)
}

// safeGo is the internal implementation.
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
