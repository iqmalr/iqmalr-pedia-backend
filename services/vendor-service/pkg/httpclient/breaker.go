package httpclient

import (
	"errors"
	"sync"
	"time"
)

var ErrCircuitOpen = errors.New("circuit breaker open: upstream calls paused")

const (
	breakerFailureThreshold = 5
	breakerCooldown         = 30 * time.Second
)

type breaker struct {
	mu     sync.Mutex
	failN  int
	openAt time.Time
}

func (b *breaker) allow() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.openAt.IsZero() {
		return nil
	}
	if time.Since(b.openAt) >= breakerCooldown {
		b.openAt = time.Time{}
		b.failN = 0
		return nil
	}
	return ErrCircuitOpen
}

func (b *breaker) recordSuccess() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.failN = 0
	b.openAt = time.Time{}
}

func (b *breaker) recordFailure() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.failN++
	if b.failN >= breakerFailureThreshold {
		b.openAt = time.Now()
		b.failN = 0
	}
}
