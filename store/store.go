package store

import (
	"sync"
	"time"
)

type entry struct {
	value     string
	expiresAt time.Time // zero value = no expiry
}

func (e entry) expired() bool {
	return !e.expiresAt.IsZero() && time.Now().After(e.expiresAt)
}

type Store struct {
	mu   sync.RWMutex
	data map[string]entry
}

func NewStore() *Store {
	return &Store{
		data: make(map[string]entry),
	}
}

// Set writes key→value with optional TTL (0 = no expiry).
func (s *Store) Set(key, value string, ttl time.Duration) {
	e := entry{value: value}
	if ttl > 0 {
		e.expiresAt = time.Now().Add(ttl)
	}

	s.mu.Lock()
	s.data[key] = e
	s.mu.Unlock()
}

// Get returns (value, true) if key exists and hasn't expired.
func (s *Store) Get(key string) (string, bool) {
	s.mu.RLock()
	e, ok := s.data[key]
	s.mu.RUnlock()

	if !ok || e.expired() {
		return "", false
	}
	return e.value, true
}

// Delete removes key. Returns true if key existed.
func (s *Store) Delete(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, ok := s.data[key]
	if ok {
		delete(s.data, key)
	}
	return ok
}

// Keys returns all non-expired keys. Used by AOF replay validation + TTL sweeper.
func (s *Store) Keys() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	keys := make([]string, 0, len(s.data))
	for k, e := range s.data {
		if !e.expired() {
			keys = append(keys, k)
		}
	}
	return keys
}

// deleteExpired removes all expired keys. Called by TTL sweeper.
func (s *Store) deleteExpired() {
	s.mu.Lock()
	defer s.mu.Unlock()

	for k, e := range s.data {
		if e.expired() {
			delete(s.data, k)
		}
	}
}