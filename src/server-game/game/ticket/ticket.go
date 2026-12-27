package ticket

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"sync"
	"time"
)

const (
	loginTicketTTL        = 30 * time.Second
	loginTicketTokenBytes = 32
	loginTicketMaxEntries = 10000
)

var (
	ErrInvalidAccountID = errors.New("invalid account id")
	ErrCapacityExceeded = errors.New("login ticket capacity exceeded")
	Store               = NewStore()
)

type loginTicketEntry struct {
	accountID int
	expiresAt time.Time
}

type LoginTicketStore struct {
	mu      sync.Mutex
	ttl     time.Duration
	now     func() time.Time
	entries map[string]loginTicketEntry
}

func NewStore() *LoginTicketStore {
	return &LoginTicketStore{
		ttl:     loginTicketTTL,
		now:     time.Now,
		entries: make(map[string]loginTicketEntry),
	}
}

func (s *LoginTicketStore) Issue(accountID int) (string, int, error) {
	if accountID <= 0 {
		return "", 0, ErrInvalidAccountID
	}
	var raw [loginTicketTokenBytes]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", 0, err
	}
	token := hex.EncodeToString(raw[:])
	now := s.now()

	s.mu.Lock()
	defer s.mu.Unlock()
	s.pruneLocked(now)
	if len(s.entries) >= loginTicketMaxEntries {
		return "", 0, ErrCapacityExceeded
	}
	s.entries[token] = loginTicketEntry{
		accountID: accountID,
		expiresAt: now.Add(s.ttl),
	}
	return token, int(s.ttl / time.Second), nil
}

func (s *LoginTicketStore) Consume(token string) (int, bool) {
	if token == "" {
		return 0, false
	}
	now := s.now()

	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.entries[token]
	if !ok {
		return 0, false
	}
	delete(s.entries, token)
	if now.After(entry.expiresAt) {
		return 0, false
	}
	return entry.accountID, true
}

func (s *LoginTicketStore) pruneLocked(now time.Time) {
	for token, entry := range s.entries {
		if now.After(entry.expiresAt) {
			delete(s.entries, token)
		}
	}
}
