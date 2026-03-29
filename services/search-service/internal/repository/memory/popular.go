package memory

import (
	"sort"
	"strings"
	"sync"
)

// PopularTracker menyimpan hitungan keyword populer in-memory (target arsitektur: Redis).
type PopularTracker struct {
	mu sync.Mutex
	m  map[string]int64
}

func NewPopularTracker() *PopularTracker {
	return &PopularTracker{m: make(map[string]int64)}
}

func (t *PopularTracker) Record(q string) {
	q = strings.TrimSpace(strings.ToLower(q))
	if len(q) < 2 {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.m[q]++
}

func (t *PopularTracker) Top(limit int) []KeywordCount {
	if limit <= 0 {
		limit = 10
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	type kv struct {
		k string
		v int64
	}
	list := make([]kv, 0, len(t.m))
	for k, v := range t.m {
		list = append(list, kv{k, v})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].v == list[j].v {
			return list[i].k < list[j].k
		}
		return list[i].v > list[j].v
	})
	if len(list) > limit {
		list = list[:limit]
	}
	out := make([]KeywordCount, len(list))
	for i, e := range list {
		out[i] = KeywordCount{Keyword: e.k, Count: e.v}
	}
	return out
}

type KeywordCount struct {
	Keyword string `json:"keyword"`
	Count   int64  `json:"count"`
}
