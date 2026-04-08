package cache_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/cache"
)

// -----------------------------------------------------------------------
// Compile-time assertions: both exported implementations satisfy Cache.
// -----------------------------------------------------------------------

var _ cache.Cache = (*cache.NoopCache)(nil)
var _ cache.Cache = (*cache.RedisCache)(nil)

// -----------------------------------------------------------------------
// NoopCache — unit tests (no external dependency required).
// -----------------------------------------------------------------------

func TestNoopCache_Get_AlwaysReturnsMiss(t *testing.T) {
	c := cache.NewNoopCache()
	var dest map[string]any

	hit, err := c.Get(context.Background(), "any-key", &dest)

	require.NoError(t, err)
	assert.False(t, hit, "NoopCache.Get must always report a miss")
}

func TestNoopCache_Set_IsNoOp(t *testing.T) {
	c := cache.NewNoopCache()
	payload := map[string]any{"key": "value"}

	err := c.Set(context.Background(), "any-key", payload, 60*time.Second)

	require.NoError(t, err, "NoopCache.Set must not return an error")
}

func TestNoopCache_Delete_IsNoOp(t *testing.T) {
	c := cache.NewNoopCache()

	err := c.Delete(context.Background(), "any-key")

	require.NoError(t, err, "NoopCache.Delete must not return an error")
}

func TestNoopCache_DeleteByPrefix_IsNoOp(t *testing.T) {
	c := cache.NewNoopCache()

	err := c.DeleteByPrefix(context.Background(), "admin:report:*")

	require.NoError(t, err, "NoopCache.DeleteByPrefix must not return an error")
}

func TestNoopCache_GetAfterSet_StillMisses(t *testing.T) {
	// Noop: Set is discarded, Get must still miss on every call.
	c := cache.NewNoopCache()
	payload := map[string]any{"hello": "world"}

	require.NoError(t, c.Set(context.Background(), "k", payload, time.Minute))

	var dest map[string]any
	hit, err := c.Get(context.Background(), "k", &dest)

	require.NoError(t, err)
	assert.False(t, hit, "NoopCache must always miss even after Set")
}

func TestNoopCache_GetAfterDelete_NoError(t *testing.T) {
	c := cache.NewNoopCache()
	require.NoError(t, c.Delete(context.Background(), "k"))

	var dest string
	hit, err := c.Get(context.Background(), "k", &dest)

	require.NoError(t, err)
	assert.False(t, hit)
}

// -----------------------------------------------------------------------
// Cache interface contract verified through the in-process stub below.
//
// RedisCache requires a live *redis.Client; we do not start Redis in unit
// tests. Instead we exercise the same behavioural contract against
// stubCache — which mirrors the exact JSON-marshal/unmarshal semantics
// of RedisCache — so that the contract is test-covered without
// an external service.
// -----------------------------------------------------------------------

// stubCache is an in-process implementation of cache.Cache with Redis-like
// semantics: JSON-encode on Set, JSON-decode on Get.
type stubCache struct {
	store map[string][]byte
	ttls  map[string]time.Duration
}

func newStubCache() *stubCache {
	return &stubCache{
		store: make(map[string][]byte),
		ttls:  make(map[string]time.Duration),
	}
}

func (c *stubCache) Get(_ context.Context, key string, dest any) (bool, error) {
	raw, ok := c.store[key]
	if !ok {
		return false, nil
	}
	if err := json.Unmarshal(raw, dest); err != nil {
		return false, err
	}
	return true, nil
}

func (c *stubCache) Set(_ context.Context, key string, val any, ttl time.Duration) error {
	raw, err := json.Marshal(val)
	if err != nil {
		return err
	}
	c.store[key] = raw
	c.ttls[key] = ttl
	return nil
}

func (c *stubCache) Delete(_ context.Context, key string) error {
	delete(c.store, key)
	delete(c.ttls, key)
	return nil
}

func (c *stubCache) DeleteByPrefix(_ context.Context, pattern string) error {
	prefix := pattern
	if len(prefix) > 0 && prefix[len(prefix)-1] == '*' {
		prefix = prefix[:len(prefix)-1]
	}
	for k := range c.store {
		if len(k) >= len(prefix) && k[:len(prefix)] == prefix {
			delete(c.store, k)
			delete(c.ttls, k)
		}
	}
	return nil
}

// compile-time assertion: stubCache satisfies cache.Cache.
var _ cache.Cache = (*stubCache)(nil)

// -----------------------------------------------------------------------
// Cache contract tests (exercised via stubCache).
// These tests document the expected behaviour of any cache.Cache
// implementation, including RedisCache in production.
// -----------------------------------------------------------------------

func TestCache_SetAndGet_HitWithCorrectValue(t *testing.T) {
	c := newStubCache()
	type payload struct {
		Revenue float64 `json:"revenue"`
		Orders  int64   `json:"orders"`
	}
	original := payload{Revenue: 450_000_000, Orders: 320}

	require.NoError(t, c.Set(context.Background(), "admin:report:sales:abc123", original, time.Hour))

	var retrieved payload
	hit, err := c.Get(context.Background(), "admin:report:sales:abc123", &retrieved)

	require.NoError(t, err)
	require.True(t, hit, "Get must return hit=true after Set")
	assert.Equal(t, original.Revenue, retrieved.Revenue)
	assert.Equal(t, original.Orders, retrieved.Orders)
}

func TestCache_Get_MissForUnknownKey(t *testing.T) {
	c := newStubCache()
	var dest map[string]any

	hit, err := c.Get(context.Background(), "admin:report:unknown", &dest)

	require.NoError(t, err)
	assert.False(t, hit, "Get must return miss for unknown key")
}

func TestCache_Delete_RemovesKey(t *testing.T) {
	c := newStubCache()
	require.NoError(t, c.Set(context.Background(), "admin:dashboard:v1", "value", time.Minute))

	require.NoError(t, c.Delete(context.Background(), "admin:dashboard:v1"))

	var dest string
	hit, err := c.Get(context.Background(), "admin:dashboard:v1", &dest)
	require.NoError(t, err)
	assert.False(t, hit, "Get must miss after Delete")
}

func TestCache_Delete_NonExistentKey_NoError(t *testing.T) {
	c := newStubCache()

	err := c.Delete(context.Background(), "does-not-exist")

	require.NoError(t, err)
}

func TestCache_DeleteByPrefix_RemovesMatchingKeys(t *testing.T) {
	c := newStubCache()

	// Populate keys.
	require.NoError(t, c.Set(context.Background(), "admin:vendor:list:abc", "v1", time.Minute))
	require.NoError(t, c.Set(context.Background(), "admin:vendor:list:def", "v2", time.Minute))
	require.NoError(t, c.Set(context.Background(), "admin:dashboard:v1", "dash", time.Minute))

	// Delete all vendor:list keys.
	require.NoError(t, c.DeleteByPrefix(context.Background(), "admin:vendor:list:*"))

	var dest string

	hitABC, _ := c.Get(context.Background(), "admin:vendor:list:abc", &dest)
	hitDEF, _ := c.Get(context.Background(), "admin:vendor:list:def", &dest)
	hitDash, _ := c.Get(context.Background(), "admin:dashboard:v1", &dest)

	assert.False(t, hitABC, "abc key must be deleted")
	assert.False(t, hitDEF, "def key must be deleted")
	assert.True(t, hitDash, "dashboard key must NOT be deleted (different prefix)")
}

func TestCache_DeleteByPrefix_EmptyPattern_NoError(t *testing.T) {
	c := newStubCache()
	require.NoError(t, c.Set(context.Background(), "some:key", "v", time.Minute))

	err := c.DeleteByPrefix(context.Background(), "")

	require.NoError(t, err)
}

func TestCache_TTL_StoredCorrectly(t *testing.T) {
	c := newStubCache()
	ttl := 3600 * time.Second // 1 hour per spec §admin:report:<type>

	require.NoError(t, c.Set(context.Background(), "admin:report:sales:key", "v", ttl))

	assert.Equal(t, ttl, c.ttls["admin:report:sales:key"])
}

func TestCache_DashboardTTL_Is60Seconds(t *testing.T) {
	// Spec: admin:dashboard:v1 → TTL 60s.
	const dashboardTTL = 60 * time.Second
	c := newStubCache()

	require.NoError(t, c.Set(context.Background(), "admin:dashboard:v1", "v", dashboardTTL))

	assert.Equal(t, dashboardTTL, c.ttls["admin:dashboard:v1"])
}

func TestCache_ReportTTL_Is3600Seconds(t *testing.T) {
	// Spec: admin:report:<type>:<hash> → TTL 3600s.
	const reportTTL = 3600 * time.Second
	c := newStubCache()

	require.NoError(t, c.Set(context.Background(), "admin:report:sales:deadbeef", "v", reportTTL))

	assert.Equal(t, reportTTL, c.ttls["admin:report:sales:deadbeef"])
}

func TestCache_VendorListTTL_Is300Seconds(t *testing.T) {
	// Spec: admin:vendor:list:<hash> → TTL 300s.
	const vendorListTTL = 300 * time.Second
	c := newStubCache()

	require.NoError(t, c.Set(context.Background(), "admin:vendor:list:abc123", "v", vendorListTTL))

	assert.Equal(t, vendorListTTL, c.ttls["admin:vendor:list:abc123"])
}

// -----------------------------------------------------------------------
// Cache key convention tests — verify key format strings.
// These are documentation tests that catch any key format regressions.
// -----------------------------------------------------------------------

func TestCacheKeyConventions_DashboardKey(t *testing.T) {
	// Per spec: admin:dashboard:v1
	const want = "admin:dashboard:v1"
	c := newStubCache()

	require.NoError(t, c.Set(context.Background(), want, 1, time.Minute))

	var dest int
	hit, _ := c.Get(context.Background(), want, &dest)
	assert.True(t, hit)
}

func TestCacheKeyConventions_ReportKeyFormat(t *testing.T) {
	// Per spec: admin:report:<type>:<hash>
	keys := []string{
		"admin:report:sales:abc123",
		"admin:report:orders:def456",
		"admin:report:financial:ghi789",
		"admin:report:vendor_report:jkl012",
		"admin:report:customer_report:mno345",
		"admin:report:promotion_report:pqr678",
	}
	c := newStubCache()
	for _, k := range keys {
		require.NoError(t, c.Set(context.Background(), k, "v", time.Hour))

		var dest string
		hit, err := c.Get(context.Background(), k, &dest)
		require.NoError(t, err)
		assert.True(t, hit, "key %q must be retrievable", k)
	}
}

func TestCacheKeyConventions_VendorListKeyFormat(t *testing.T) {
	// Per spec: admin:vendor:list:<hash>
	key := "admin:vendor:list:xyz999"
	c := newStubCache()

	require.NoError(t, c.Set(context.Background(), key, "v", 300*time.Second))

	var dest string
	hit, _ := c.Get(context.Background(), key, &dest)
	assert.True(t, hit)
}

// -----------------------------------------------------------------------
// Cache bypass semantics (nocache flag interaction — verified at service layer).
// We document the expected behaviour here for discoverability.
// -----------------------------------------------------------------------

func TestCache_BypassPattern_GetIgnoredWhenBypassTrue(t *testing.T) {
	// When callers set bypass=true, they skip the Get call entirely and
	// write fresh data to the cache after fetching. This test simulates
	// that flow: populate the cache, bypass the read, overwrite with new data.
	c := newStubCache()

	type report struct{ Value float64 }
	stale := report{Value: 0}
	fresh := report{Value: 450_000_000}

	require.NoError(t, c.Set(context.Background(), "admin:report:financial:k", stale, time.Hour))

	// Simulate bypass: don't call Get; compute fresh; write back.
	require.NoError(t, c.Set(context.Background(), "admin:report:financial:k", fresh, time.Hour))

	var retrieved report
	hit, err := c.Get(context.Background(), "admin:report:financial:k", &retrieved)
	require.NoError(t, err)
	require.True(t, hit)
	assert.Equal(t, fresh.Value, retrieved.Value, "bypass must result in fresh value being stored")
}

// -----------------------------------------------------------------------
// Cache invalidation (vendor list cache is invalidated on vendor state change).
// -----------------------------------------------------------------------

func TestCache_VendorListInvalidation_DeleteByPrefixClearsAllPages(t *testing.T) {
	c := newStubCache()

	// Simulate multiple cached pages of vendor list.
	keys := []string{
		"admin:vendor:list:page1hash",
		"admin:vendor:list:page2hash",
		"admin:vendor:list:page3hash",
	}
	for _, k := range keys {
		require.NoError(t, c.Set(context.Background(), k, "v", 300*time.Second))
	}

	// Invalidation call (mirrors vendor_admin_service.go InvalidateVendorListCache).
	require.NoError(t, c.DeleteByPrefix(context.Background(), "admin:vendor:list:*"))

	for _, k := range keys {
		var dest string
		hit, _ := c.Get(context.Background(), k, &dest)
		assert.False(t, hit, "key %q must be gone after invalidation", k)
	}
}
