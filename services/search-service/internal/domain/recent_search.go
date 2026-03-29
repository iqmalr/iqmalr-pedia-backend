package domain

import (
	"time"

	"github.com/google/uuid"
)

// RecentSearch entitas riwayat pencarian pengguna (disimpan di search_db / PostgreSQL).
type RecentSearch struct {
	ID         uuid.UUID
	Query      string
	SearchedAt time.Time
}
