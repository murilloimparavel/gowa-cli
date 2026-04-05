package whatsapp

import (
	"context"
	"math/rand"
	"time"

	"go.mau.fi/whatsmeow/types"
)

// SimulatePresence sends a human-like presence sequence before a message send:
// online → composing → delay → (caller sends) → paused → delay → offline.
//
// The caller is responsible for the actual send between the composing delay
// and the paused phase. This function returns after the composing delay,
// and the caller should call FinishPresence after send completes.
func SimulatePresence(ctx context.Context, w *WaClient, chatJID string, msgLen int) error {
	// 1. Go online
	if err := w.SetPresence(ctx, types.PresenceAvailable); err != nil {
		return err
	}

	// 2. Start composing
	if err := w.SendChatPresence(ctx, chatJID, true); err != nil {
		return err
	}

	// 3. Typing delay based on message length
	delay := typingDelay(msgLen)
	select {
	case <-time.After(delay):
	case <-ctx.Done():
		return ctx.Err()
	}

	return nil
}

// FinishPresence sends the post-send presence sequence: paused → delay → offline.
func FinishPresence(ctx context.Context, w *WaClient, chatJID string) {
	// Stop composing
	_ = w.SendChatPresence(ctx, chatJID, false)

	// Random 1-3s delay before going offline
	delay := time.Duration(1000+rand.Intn(2000)) * time.Millisecond
	select {
	case <-time.After(delay):
	case <-ctx.Done():
	}

	// Go offline
	_ = w.SetPresence(ctx, types.PresenceUnavailable)
}

// typingDelay calculates a human-like typing delay: max(2s, min(len/50, 15s)).
func typingDelay(msgLen int) time.Duration {
	delay := time.Duration(msgLen/50) * time.Second
	if delay < 2*time.Second {
		delay = 2 * time.Second
	}
	if delay > 15*time.Second {
		delay = 15 * time.Second
	}
	return delay
}
