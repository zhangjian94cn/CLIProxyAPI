// Package sessionmodel provides an in-memory store for session-level model routing.
// It maps Claude Code session IDs to target model names, enabling per-conversation
// model switching through the Unify Hub gateway.
package sessionmodel

import (
	"sync"
	"time"

	log "github.com/sirupsen/logrus"
)

// Mapping holds a session-to-model binding with timestamps.
type Mapping struct {
	Model     string    `json:"model"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Store is a concurrent-safe in-memory session→model mapping store.
type Store struct {
	mu       sync.RWMutex
	mappings map[string]Mapping

	// lastSeenMu guards lastSeenSessionID.
	lastSeenMu        sync.Mutex
	lastSeenSessionID string
	lastSeenTime      time.Time
}

var (
	globalStore     *Store
	globalStoreOnce sync.Once
)

// GetGlobalStore returns the singleton session model store.
// On first call it also starts a background cleanup goroutine.
func GetGlobalStore() *Store {
	globalStoreOnce.Do(func() {
		globalStore = &Store{
			mappings: make(map[string]Mapping),
		}
		go globalStore.cleanupLoop()
	})
	return globalStore
}

// Set creates or updates a session→model mapping.
func (s *Store) Set(sessionID, model string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	if existing, ok := s.mappings[sessionID]; ok {
		existing.Model = model
		existing.UpdatedAt = now
		s.mappings[sessionID] = existing
	} else {
		s.mappings[sessionID] = Mapping{
			Model:     model,
			CreatedAt: now,
			UpdatedAt: now,
		}
	}
}

// Get returns the mapped model for a session, or ("", false) if not found.
func (s *Store) Get(sessionID string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	m, ok := s.mappings[sessionID]
	if !ok {
		return "", false
	}
	return m.Model, true
}

// GetMapping returns the full Mapping for a session.
func (s *Store) GetMapping(sessionID string) (Mapping, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	m, ok := s.mappings[sessionID]
	return m, ok
}

// Delete removes a session→model mapping.
func (s *Store) Delete(sessionID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.mappings[sessionID]; !ok {
		return false
	}
	delete(s.mappings, sessionID)
	return true
}

// List returns a snapshot of all current mappings.
func (s *Store) List() map[string]Mapping {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make(map[string]Mapping, len(s.mappings))
	for k, v := range s.mappings {
		result[k] = v
	}
	return result
}

// Cleanup removes mappings older than maxAge based on UpdatedAt.
func (s *Store) Cleanup(maxAge time.Duration) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	cutoff := time.Now().Add(-maxAge)
	removed := 0
	for id, m := range s.mappings {
		if m.UpdatedAt.Before(cutoff) {
			delete(s.mappings, id)
			removed++
		}
	}
	return removed
}

// RecordLastSeen records the session ID of the most recent API request.
// This allows the /current endpoint to discover which session is active.
func (s *Store) RecordLastSeen(sessionID string) {
	if sessionID == "" {
		return
	}
	s.lastSeenMu.Lock()
	defer s.lastSeenMu.Unlock()
	s.lastSeenSessionID = sessionID
	s.lastSeenTime = time.Now()
}

// LastSeen returns the session ID and timestamp of the most recent API request.
func (s *Store) LastSeen() (sessionID string, lastSeen time.Time) {
	s.lastSeenMu.Lock()
	defer s.lastSeenMu.Unlock()
	return s.lastSeenSessionID, s.lastSeenTime
}

func (s *Store) cleanupLoop() {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()
	for range ticker.C {
		removed := s.Cleanup(24 * time.Hour)
		if removed > 0 {
			log.Infof("sessionmodel: cleaned up %d stale session mappings", removed)
		}
	}
}
