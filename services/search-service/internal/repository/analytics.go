package repository

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AnalyticsRepository struct {
	pool *pgxpool.Pool
}

func NewAnalyticsRepository(pool *pgxpool.Pool) *AnalyticsRepository {
	return &AnalyticsRepository{pool: pool}
}

func (r *AnalyticsRepository) RecordQuery(ctx context.Context, query string, resultCount int, userID *uuid.UUID) error {
	if r.pool == nil {
		return nil
	}
	q := strings.TrimSpace(strings.ToLower(query))
	if q == "" {
		return nil
	}
	var uid any
	if userID != nil {
		uid = *userID
	}
	_, err := r.pool.Exec(ctx, `
		INSERT INTO search_query_logs (query_norm, result_count, user_id) VALUES ($1, $2, $3)
	`, q, resultCount, uid)
	return err
}

func (r *AnalyticsRepository) RecordClick(ctx context.Context, query, productID string, position int, sessionID string, userID *uuid.UUID) error {
	if r.pool == nil {
		return nil
	}
	q := strings.TrimSpace(strings.ToLower(query))
	if q == "" || strings.TrimSpace(productID) == "" {
		return nil
	}
	if position < 0 {
		position = 0
	}
	var uid any
	if userID != nil {
		uid = *userID
	}
	sid := strings.TrimSpace(sessionID)
	if sid == "" {
		sid = ""
	}
	_, err := r.pool.Exec(ctx, `
		INSERT INTO search_click_events (query_norm, product_id, position, session_id, user_id)
		VALUES ($1, $2, $3, NULLIF($4, ''), $5)
	`, q, strings.TrimSpace(productID), position, sid, uid)
	return err
}

type QueryStat struct {
	Query        string  `json:"query"`
	Count        int64   `json:"count"`
	AvgResults   float64 `json:"avg_results"`
}

type ZeroResultStat struct {
	Query string `json:"query"`
	Count int64  `json:"count"`
}

type PositionCTR struct {
	Position int   `json:"position"`
	Clicks   int64 `json:"clicks"`
}

type DailyTrend struct {
	Date     string `json:"date"`
	Searches int64  `json:"searches"`
	Clicks   int64  `json:"clicks"`
}

type AdminAnalyticsSummary struct {
	PeriodStart            time.Time     `json:"period_start"`
	PeriodEnd              time.Time     `json:"period_end"`
	TotalSearches          int64         `json:"total_searches"`
	TotalClicks            int64         `json:"total_clicks"`
	UniqueQueries          int64         `json:"unique_queries"`
	AvgResultsPerQuery     float64       `json:"avg_results_per_query"`
	ZeroResultSearchCount  int64         `json:"zero_result_search_count"`
	ZeroResultRate         float64       `json:"zero_result_rate"`
	ClickThroughRate       float64       `json:"click_through_rate"`
	TopSearches            []QueryStat   `json:"top_searches"`
	ZeroResultSearches     []ZeroResultStat `json:"zero_result_searches"`
	ClicksByPosition       []PositionCTR `json:"clicks_by_position"`
	DailyTrends            []DailyTrend  `json:"daily_trends"`
}

func (r *AnalyticsRepository) AdminSummary(ctx context.Context, since, until time.Time) (*AdminAnalyticsSummary, error) {
	out := &AdminAnalyticsSummary{PeriodStart: since, PeriodEnd: until}
	if r.pool == nil {
		return out, nil
	}

	_ = r.pool.QueryRow(ctx, `
		SELECT COUNT(*)::bigint, COALESCE(AVG(result_count)::float8, 0)
		FROM search_query_logs WHERE created_at >= $1 AND created_at < $2
	`, since, until).Scan(&out.TotalSearches, &out.AvgResultsPerQuery)

	_ = r.pool.QueryRow(ctx, `
		SELECT COUNT(*)::bigint FROM search_click_events WHERE created_at >= $1 AND created_at < $2
	`, since, until).Scan(&out.TotalClicks)

	_ = r.pool.QueryRow(ctx, `
		SELECT COUNT(DISTINCT query_norm)::bigint FROM search_query_logs WHERE created_at >= $1 AND created_at < $2
	`, since, until).Scan(&out.UniqueQueries)

	_ = r.pool.QueryRow(ctx, `
		SELECT COUNT(*)::bigint FROM search_query_logs
		WHERE result_count = 0 AND created_at >= $1 AND created_at < $2
	`, since, until).Scan(&out.ZeroResultSearchCount)

	if out.TotalSearches > 0 {
		out.ZeroResultRate = float64(out.ZeroResultSearchCount) / float64(out.TotalSearches)
		out.ClickThroughRate = float64(out.TotalClicks) / float64(out.TotalSearches)
	}

	rows, err := r.pool.Query(ctx, `
		SELECT query_norm, COUNT(*)::bigint, COALESCE(AVG(result_count)::float8, 0)
		FROM search_query_logs
		WHERE created_at >= $1 AND created_at < $2
		GROUP BY query_norm
		ORDER BY COUNT(*) DESC
		LIMIT 50
	`, since, until)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var s QueryStat
			if err := rows.Scan(&s.Query, &s.Count, &s.AvgResults); err == nil {
				out.TopSearches = append(out.TopSearches, s)
			}
		}
	}

	rows2, err := r.pool.Query(ctx, `
		SELECT query_norm, COUNT(*)::bigint
		FROM search_query_logs
		WHERE result_count = 0 AND created_at >= $1 AND created_at < $2
		GROUP BY query_norm
		ORDER BY COUNT(*) DESC
		LIMIT 30
	`, since, until)
	if err == nil {
		defer rows2.Close()
		for rows2.Next() {
			var z ZeroResultStat
			if err := rows2.Scan(&z.Query, &z.Count); err == nil {
				out.ZeroResultSearches = append(out.ZeroResultSearches, z)
			}
		}
	}

	rows3, err := r.pool.Query(ctx, `
		SELECT position, COUNT(*)::bigint
		FROM search_click_events
		WHERE created_at >= $1 AND created_at < $2
		GROUP BY position
		ORDER BY position ASC
	`, since, until)
	if err == nil {
		defer rows3.Close()
		for rows3.Next() {
			var p PositionCTR
			if err := rows3.Scan(&p.Position, &p.Clicks); err == nil {
				out.ClicksByPosition = append(out.ClicksByPosition, p)
			}
		}
	}

	searchDay := make(map[string]int64)
	rows4, err := r.pool.Query(ctx, `
		SELECT to_char(date_trunc('day', created_at AT TIME ZONE 'UTC'), 'YYYY-MM-DD'), COUNT(*)::bigint
		FROM search_query_logs
		WHERE created_at >= $1 AND created_at < $2
		GROUP BY 1 ORDER BY 1
	`, since, until)
	if err == nil {
		defer rows4.Close()
		for rows4.Next() {
			var d string
			var n int64
			if err := rows4.Scan(&d, &n); err == nil {
				searchDay[d] = n
			}
		}
	}
	clickDay := make(map[string]int64)
	rows5, err := r.pool.Query(ctx, `
		SELECT to_char(date_trunc('day', created_at AT TIME ZONE 'UTC'), 'YYYY-MM-DD'), COUNT(*)::bigint
		FROM search_click_events
		WHERE created_at >= $1 AND created_at < $2
		GROUP BY 1 ORDER BY 1
	`, since, until)
	if err == nil {
		defer rows5.Close()
		for rows5.Next() {
			var d string
			var n int64
			if err := rows5.Scan(&d, &n); err == nil {
				clickDay[d] = n
			}
		}
	}
	allDays := make(map[string]struct{})
	for d := range searchDay {
		allDays[d] = struct{}{}
	}
	for d := range clickDay {
		allDays[d] = struct{}{}
	}
	for d := range allDays {
		out.DailyTrends = append(out.DailyTrends, DailyTrend{
			Date: d, Searches: searchDay[d], Clicks: clickDay[d],
		})
	}
	// sort daily trends by date
	sort.Slice(out.DailyTrends, func(i, j int) bool {
		return out.DailyTrends[i].Date < out.DailyTrends[j].Date
	})

	return out, nil
}
