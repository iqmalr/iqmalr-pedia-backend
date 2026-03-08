package oauthstate

import (
	"sync"
	"time"
)

const stateTTL = 10 * time.Minute

type stateEntry struct {
	createdAt time.Time
}

var (
	mu    sync.RWMutex
	store = make(map[string]stateEntry)
)

// Save menyimpan state untuk validasi CSRF (one-time use, TTL 10 menit).
func Save(state string) {
	mu.Lock()
	defer mu.Unlock()
	store[state] = stateEntry{createdAt: time.Now()}
}

// Consume memvalidasi state dan menghapusnya. Mengembalikan true jika state valid dan belum kedaluwarsa.
func Consume(state string) bool {
	mu.Lock()
	defer mu.Unlock()
	e, ok := store[state]
	if !ok {
		return false
	}
	delete(store, state)
	return time.Since(e.createdAt) < stateTTL
}
