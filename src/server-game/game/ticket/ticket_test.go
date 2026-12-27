package ticket

import (
	"testing"
	"time"
)

func TestLoginTicketStoreIssueAndConsume(t *testing.T) {
	now := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
	store := &LoginTicketStore{
		ttl:     30 * time.Second,
		now:     func() time.Time { return now },
		entries: make(map[string]loginTicketEntry),
	}

	token, expiresIn, err := store.Issue(42)
	if err != nil {
		t.Fatalf("Issue failed: %v", err)
	}
	if len(token) != loginTicketTokenBytes*2 || expiresIn != 30 {
		t.Fatalf("unexpected token len=%d expiresIn=%d", len(token), expiresIn)
	}

	// Valid single consumption
	accountID, ok := store.Consume(token)
	if !ok || accountID != 42 {
		t.Fatalf("Consume = (%d, %v), want (42, true)", accountID, ok)
	}
	// Replay must fail
	if _, ok := store.Consume(token); ok {
		t.Fatal("expected replay consume to fail")
	}

	// Expired ticket must fail
	expiredToken, _, err := store.Issue(99)
	if err != nil {
		t.Fatalf("Issue failed: %v", err)
	}
	now = now.Add(31 * time.Second)
	if _, ok := store.Consume(expiredToken); ok {
		t.Fatal("expected expired ticket consume to fail")
	}
}
