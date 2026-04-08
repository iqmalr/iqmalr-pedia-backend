package cache

import (
	"context"
	"time"
)

// NoopCache is a no-op Cache used when Redis is unavailable.
// Get always reports a miss; Set and Delete are silent no-ops.
type NoopCache struct{}

// NewNoopCache returns a NoopCache.
func NewNoopCache() *NoopCache { return &NoopCache{} }

func (n *NoopCache) Get(_ context.Context, _ string, _ any) (bool, error) {
	return false, nil
}

func (n *NoopCache) Set(_ context.Context, _ string, _ any, _ time.Duration) error {
	return nil
}

func (n *NoopCache) Delete(_ context.Context, _ string) error {
	return nil
}

func (n *NoopCache) DeleteByPrefix(_ context.Context, _ string) error {
	return nil
}
