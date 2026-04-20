package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SearchConfigRepository struct {
	pool *pgxpool.Pool
}

func NewSearchConfigRepository(pool *pgxpool.Pool) *SearchConfigRepository {
	return &SearchConfigRepository{pool: pool}
}

type SynonymRow struct {
	ID          uuid.UUID `json:"id"`
	SynonymSet  string    `json:"synonym_set"`
	Terms       []string  `json:"terms"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func parseSynonymTerms(set string) []string {
	set = strings.TrimSpace(set)
	if set == "" {
		return nil
	}
	parts := strings.Split(set, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func (r *SearchConfigRepository) ListSynonyms(ctx context.Context) ([]SynonymRow, error) {
	if r.pool == nil {
		return nil, nil
	}
	rows, err := r.pool.Query(ctx, `
		SELECT id, synonym_set, created_at, updated_at
		FROM search_synonyms
		ORDER BY updated_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SynonymRow
	for rows.Next() {
		var s SynonymRow
		if err := rows.Scan(&s.ID, &s.SynonymSet, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		s.Terms = parseSynonymTerms(s.SynonymSet)
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *SearchConfigRepository) AddSynonyms(ctx context.Context, terms []string) (*SynonymRow, error) {
	if r.pool == nil {
		return nil, fmt.Errorf("database unavailable")
	}
	var cleaned []string
	for _, t := range terms {
		t = strings.TrimSpace(t)
		if t != "" {
			cleaned = append(cleaned, t)
		}
	}
	if len(cleaned) < 2 {
		return nil, fmt.Errorf("at least two terms required for a synonym set")
	}
	set := strings.Join(cleaned, ", ")
	var id uuid.UUID
	var created, updated time.Time
	err := r.pool.QueryRow(ctx, `
		INSERT INTO search_synonyms (synonym_set) VALUES ($1)
		RETURNING id, created_at, updated_at
	`, set).Scan(&id, &created, &updated)
	if err != nil {
		return nil, err
	}
	return &SynonymRow{ID: id, SynonymSet: set, Terms: cleaned, CreatedAt: created, UpdatedAt: updated}, nil
}

func (r *SearchConfigRepository) DeleteSynonym(ctx context.Context, id uuid.UUID) error {
	if r.pool == nil {
		return nil
	}
	_, err := r.pool.Exec(ctx, `DELETE FROM search_synonyms WHERE id = $1`, id)
	return err
}

type StopWordRow struct {
	ID        uuid.UUID `json:"id"`
	Word      string    `json:"word"`
	CreatedAt time.Time `json:"created_at"`
}

func (r *SearchConfigRepository) ListStopWords(ctx context.Context) ([]StopWordRow, error) {
	if r.pool == nil {
		return nil, nil
	}
	rows, err := r.pool.Query(ctx, `
		SELECT id, word, created_at FROM search_stop_words ORDER BY LOWER(word)
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []StopWordRow
	for rows.Next() {
		var w StopWordRow
		if err := rows.Scan(&w.ID, &w.Word, &w.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

func (r *SearchConfigRepository) AddStopWords(ctx context.Context, words []string) (int64, error) {
	if r.pool == nil {
		return 0, fmt.Errorf("database unavailable")
	}
	var n int64
	for _, w := range words {
		w = strings.TrimSpace(w)
		if w == "" {
			continue
		}
		var exists bool
		if err := r.pool.QueryRow(ctx, `
			SELECT EXISTS(SELECT 1 FROM search_stop_words WHERE LOWER(word) = LOWER($1))
		`, w).Scan(&exists); err != nil {
			return n, err
		}
		if exists {
			continue
		}
		if _, err := r.pool.Exec(ctx, `INSERT INTO search_stop_words (word) VALUES ($1)`, w); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

func (r *SearchConfigRepository) DeleteStopWord(ctx context.Context, id uuid.UUID) error {
	if r.pool == nil {
		return nil
	}
	_, err := r.pool.Exec(ctx, `DELETE FROM search_stop_words WHERE id = $1`, id)
	return err
}

type FieldBoost struct {
	FieldKey  string  `json:"field_key"`
	Weight    float64 `json:"weight"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (r *SearchConfigRepository) ListBoosts(ctx context.Context) ([]FieldBoost, error) {
	if r.pool == nil {
		return nil, nil
	}
	rows, err := r.pool.Query(ctx, `
		SELECT field_key, weight, updated_at FROM search_field_boost ORDER BY field_key
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []FieldBoost
	for rows.Next() {
		var b FieldBoost
		if err := rows.Scan(&b.FieldKey, &b.Weight, &b.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (r *SearchConfigRepository) UpsertBoost(ctx context.Context, fieldKey string, weight float64) error {
	if r.pool == nil {
		return fmt.Errorf("database unavailable")
	}
	fieldKey = strings.TrimSpace(strings.ToLower(fieldKey))
	if fieldKey == "" {
		return fmt.Errorf("field_key required")
	}
	_, err := r.pool.Exec(ctx, `
		INSERT INTO search_field_boost (field_key, weight, updated_at)
		VALUES ($1, $2, now())
		ON CONFLICT (field_key) DO UPDATE SET weight = EXCLUDED.weight, updated_at = now()
	`, fieldKey, weight)
	return err
}
