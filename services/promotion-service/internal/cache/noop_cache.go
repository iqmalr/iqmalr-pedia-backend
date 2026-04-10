package cache

import (
	"context"
	"time"
)

// NoopCache is a no-op cache for when Redis is unavailable.
type NoopCache struct{}

func (NoopCache) Get(_ context.Context, _ string, _ any) (bool, error) { return false, nil }
func (NoopCache) Set(_ context.Context, _ string, _ any, _ time.Duration) error { return nil }
func (NoopCache) Delete(_ context.Context, _ string) error { return nil }
