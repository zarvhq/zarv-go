package cache

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"
)

// Memory is a Cache in this process only: for tests, and as the fallback of a service
// that has no shared cache. Entries expire lazily on read. When it holds max entries it
// drops the expired ones, then evicts a plain Set entry; an entry made by Add is a lock
// and is never evicted, so a full Memory refuses with ErrFull instead of letting two
// holders in.
type Memory struct {
	mu      sync.Mutex
	entries map[string]memEntry
	max     int
	now     func() time.Time
}

// ErrFull is returned when Memory holds max live locks and has nothing it may evict.
var ErrFull = errors.New("cache: memory full of locks")

type memEntry struct {
	value []byte
	exp   time.Time // zero = never
	lock  bool      // made by Add: never evicted
}

// NewMemory returns a Memory holding at most max entries (max <= 0 means 10000).
func NewMemory(max int) *Memory {
	if max <= 0 {
		max = 10000
	}
	return &Memory{entries: map[string]memEntry{}, max: max, now: time.Now}
}

func (m *Memory) live(key string) ([]byte, bool) {
	e, ok := m.entries[key]
	if !ok {
		return nil, false
	}
	if !e.exp.IsZero() && !m.now().Before(e.exp) {
		delete(m.entries, key)
		return nil, false
	}
	return e.value, true
}

func (m *Memory) put(key string, b []byte, ttl time.Duration, lock bool) error {
	// Overwriting a live lock with Set keeps it a lock: it must stay un-evictable.
	if old, ok := m.entries[key]; ok && old.lock && (old.exp.IsZero() || m.now().Before(old.exp)) {
		lock = true
	}
	if _, exists := m.entries[key]; !exists && len(m.entries) >= m.max {
		for k := range m.entries {
			m.live(k) // drops the expired ones
		}
		for k, e := range m.entries {
			if len(m.entries) < m.max {
				break
			}
			if !e.lock {
				delete(m.entries, k)
			}
		}
		if len(m.entries) >= m.max {
			return ErrFull
		}
	}
	e := memEntry{value: b, lock: lock}
	if ttl > 0 {
		e.exp = m.now().Add(ttl)
	}
	m.entries[key] = e
	return nil
}

// Get implements cache.Cache.
func (m *Memory) Get(_ context.Context, key string, out any) (bool, error) {
	m.mu.Lock()
	b, ok := m.live(key)
	m.mu.Unlock()
	if !ok {
		return false, nil
	}
	return true, json.Unmarshal(b, out)
}

// Set implements cache.Cache.
func (m *Memory) Set(_ context.Context, key string, value any, ttl time.Duration) error {
	b, err := json.Marshal(value)
	if err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.put(key, b, ttl, false)
}

// Add implements cache.Cache.
func (m *Memory) Add(_ context.Context, key string, value any, ttl time.Duration) (bool, error) {
	b, err := json.Marshal(value)
	if err != nil {
		return false, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.live(key); ok {
		return false, nil
	}
	if err := m.put(key, b, ttl, true); err != nil {
		return false, err
	}
	return true, nil
}

// Delete implements cache.Cache.
func (m *Memory) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	delete(m.entries, key)
	m.mu.Unlock()
	return nil
}
