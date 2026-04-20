package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/search-service/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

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

func (r *RecentSearchRepository) List(ctx context.Context, userID uuid.UUID, limit int) ([]domain.RecentSearch, error) {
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
	var out []domain.RecentSearch
	for rows.Next() {
		var s domain.RecentSearch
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
