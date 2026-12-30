package cmd

import (
	"context"
	"errors"
	"github.com/murilloimparavel/gowa-cli/internal/msgstore"
	"testing"
	"time"
)

func TestWaitFiltersAndDeduplicates(t *testing.T) {
	const jid = "100@lid"
	old := msgstore.Message{ChatJID: jid, Timestamp: 12, ID: "old"}
	next := msgstore.Message{ChatJID: jid, Timestamp: 12, ID: "next", Text: "hello", RawJSON: "private"}
	n := 0
	got, err := waitIncoming(context.Background(), jid, 11, true, time.Millisecond, func() ([]msgstore.Message, error) {
		n++
		if n == 1 {
			return []msgstore.Message{old}, nil
		}
		if n > 2 {
			return nil, errors.New("unexpected extra read")
		}
		return []msgstore.Message{next, next, old, {ChatJID: jid, Timestamp: 13, ID: "mine", IsFromMe: true}, {ChatJID: "200@lid", Timestamp: 13, ID: "other"}, {ChatJID: jid, Timestamp: 13, ID: "revoked", IsRevoked: true}, {ChatJID: jid, Timestamp: 11, ID: "before"}}, nil
	})
	if err != nil || len(got) != 1 || got[0]["id"] != "next" || got[0]["raw_json"] != nil {
		t.Fatalf("unexpected %v %v", got, err)
	}
}
func TestWaitResumeAndTimeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	rows := []msgstore.Message{{ChatJID: "100@lid", Timestamp: 5, ID: "a"}}
	fetch := func() ([]msgstore.Message, error) { return rows, nil }
	got, err := waitIncoming(ctx, "100@lid", 4, false, time.Millisecond, fetch)
	if err != nil || len(got) != 1 {
		t.Fatal(err)
	}
	_, err = waitIncoming(ctx, "100@lid", 5, false, time.Millisecond, fetch)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("unexpected %v", err)
	}
}
