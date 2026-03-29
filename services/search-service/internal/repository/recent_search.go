package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RecentSearch struct {
	ID         uuid.UUID `json:"id"`
	Query      string    `json:"query"`
	SearchedAt time.Time `json:"searched_at"`
}

type RecentSearchRepository struct {
	pool *pgxpool.Pool
}

func NewRecentSearchRepository(pool *pgxpool.Pool) *RecentSearchRepository {
	return &RecentSearchRepository{pool: pool}
}

func (r *RecentSearchRepository) Add(ctx context.Context, userID uuid.UUID, query string) error {
	if r.pool == nil {
		return nil
	}
	_, err := r.pool.Exec(ctx, `
		INSERT INTO recent_searches (user_id, query) VALUES ($1, $2)
	`, userID, query)
	return err
}

func (r *RecentSearchRepository) List(ctx context.Context, userID uuid.UUID, limit int) ([]RecentSearch, error) {
	if r.pool == nil {
		return nil, nil
	}
	if limit <= 0 {
		limit = 10
	}
	rows, err := r.pool.Query(ctx, `
		SELECT id, query, searched_at
		FROM recent_searches
		WHERE user_id = $1
		ORDER BY searched_at DESC
		LIMIT $2
	`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RecentSearch
	for rows.Next() {
		var s RecentSearch
		if err := rows.Scan(&s.ID, &s.Query, &s.SearchedAt); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *RecentSearchRepository) Clear(ctx context.Context, userID uuid.UUID) error {
	if r.pool == nil {
		return nil
	}
	_, err := r.pool.Exec(ctx, `DELETE FROM recent_searches WHERE user_id = $1`, userID)
	return err
}
