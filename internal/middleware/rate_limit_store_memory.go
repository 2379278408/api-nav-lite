package middleware

import (
	"sync"
	"time"
)

type memoryRateLimitStore struct {
	mu              sync.Mutex
	entries         map[string]*rateLimitEntry
	lastCleanup     time.Time
	cleanupInterval time.Duration
}

func newMemoryRateLimitStore(cleanupInterval time.Duration) *memoryRateLimitStore {
	if cleanupInterval <= 0 {
		cleanupInterval = time.Minute
	}
	return &memoryRateLimitStore{
		entries:         make(map[string]*rateLimitEntry),
		cleanupInterval: cleanupInterval,
	}
}

func (s *memoryRateLimitStore) Allow(key string, now time.Time, limit int, window time.Duration) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.shouldCleanup(now) {
		s.cleanupExpiredLocked(now, window)
	}
	entry, ok := s.entries[key]
	if !ok || now.Sub(entry.windowStart) >= window {
		entry = &rateLimitEntry{windowStart: now, count: 0}
		s.entries[key] = entry
	}
	entry.count++
	return entry.count <= limit
}

func (s *memoryRateLimitStore) shouldCleanup(now time.Time) bool {
	return s.lastCleanup.IsZero() || now.Sub(s.lastCleanup) >= s.cleanupInterval
}

func (s *memoryRateLimitStore) cleanupExpiredLocked(now time.Time, window time.Duration) {
	for key, entry := range s.entries {
		if now.Sub(entry.windowStart) >= window {
			delete(s.entries, key)
		}
	}
	s.lastCleanup = now
}
