package memory

import (
	"sort"
	"strings"
	"sync"
	"time"
)

// entry holds a single search occurrence with a timestamp.
type entry struct {
	at time.Time
}

// PopularTracker tracks keyword search frequency in memory with per-occurrence
// timestamps so results can be filtered by time period (day/week/month).
type PopularTracker struct {
	mu      sync.Mutex
	entries map[string][]entry // keyword -> slice of occurrence timestamps
}

func NewPopularTracker() *PopularTracker {
	return &PopularTracker{entries: make(map[string][]entry)}
}

// Record adds one occurrence of q with the current wall-clock time.
func (t *PopularTracker) Record(q string) {
	q = strings.TrimSpace(strings.ToLower(q))
	if len(q) < 2 {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.entries[q] = append(t.entries[q], entry{at: time.Now()})
}

// periodCutoff returns the earliest time that falls within the given period.
// Unknown period values default to "week" (7 days).
func periodCutoff(period string) time.Time {
	now := time.Now()
	switch strings.TrimSpace(strings.ToLower(period)) {
	case "day":
		return now.Add(-24 * time.Hour)
	case "month":
		return now.Add(-30 * 24 * time.Hour)
	default: // "week" or anything else
		return now.Add(-7 * 24 * time.Hour)
	}
}

// Top returns the top-limit keywords by occurrence count within period.
// period must be one of "day", "week", or "month"; anything else is treated as "week".
func (t *PopularTracker) Top(limit int, period string) []KeywordCount {
	if limit <= 0 {
		limit = 10
	}
	cutoff := periodCutoff(period)

	t.mu.Lock()
	defer t.mu.Unlock()

	type kv struct {
		k string
		v int64
	}
	list := make([]kv, 0, len(t.entries))
	for k, es := range t.entries {
		var count int64
		for _, e := range es {
			if !e.at.Before(cutoff) {
				count++
			}
		}
		if count > 0 {
			list = append(list, kv{k, count})
		}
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
