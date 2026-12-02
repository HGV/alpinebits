package alpinebits

import (
	"context"
	"sync"
)

// ClientStore keeps the result of each client's last handshake, so the router
// can hold its later requests to what was negotiated. The router identifies a
// client by the user of its basic access authentication; a store may instead
// key by anything ctx carries, such as values set by an authentication
// middleware.
type ClientStore interface {
	// Load returns what the client negotiated, by version; ok is false if it
	// never did a handshake.
	Load(ctx context.Context, user string) (negotiated VersionCapabilities, ok bool, err error)
	// Limit returns the most the client may negotiate, by version, such as an
	// override set by the server's operator; ok is false if it has no limit.
	// The handshake negotiates within it; action_OTA_Ping needs no listing.
	Limit(ctx context.Context, user string) (limit VersionCapabilities, ok bool, err error)
	// Save replaces what the client negotiated.
	Save(ctx context.Context, user string, negotiated VersionCapabilities) error
}

// InMemoryClientStore is a ClientStore for tests and single instance servers:
// it is lost on restart and not shared between instances.
type InMemoryClientStore struct {
	mu   sync.RWMutex
	data map[string]VersionCapabilities
}

func NewInMemoryClientStore() *InMemoryClientStore {
	return &InMemoryClientStore{data: make(map[string]VersionCapabilities)}
}

func (s *InMemoryClientStore) Load(_ context.Context, user string) (VersionCapabilities, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	negotiated, ok := s.data[user]
	return negotiated, ok, nil
}

// Limit reports no limit: clients may negotiate everything.
func (s *InMemoryClientStore) Limit(context.Context, string) (VersionCapabilities, bool, error) {
	return nil, false, nil
}

func (s *InMemoryClientStore) Save(_ context.Context, user string, negotiated VersionCapabilities) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[user] = negotiated
	return nil
}
