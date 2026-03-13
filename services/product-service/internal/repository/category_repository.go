package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CategoryRepository struct {
	pool *pgxpool.Pool
}

func NewCategoryRepository(pool *pgxpool.Pool) *CategoryRepository {
	return &CategoryRepository{pool: pool}
}

func (r *CategoryRepository) Create(ctx context.Context, c *domain.Category) error {
	query := `
		INSERT INTO categories (id, parent_id, name, slug, description, icon_url, image_url, level, path, position, is_active, is_featured, meta_title, meta_description, total_products, total_children, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, 0, 0, NOW(), NOW())
	`
	_, err := r.pool.Exec(ctx, query,
		c.ID, c.ParentID, c.Name, c.Slug, c.Description, c.IconURL, c.ImageURL,
		c.Level, c.Path, c.Position, c.IsActive, c.IsFeatured, c.MetaTitle, c.MetaDescription,
	)
	return err
}

func (r *CategoryRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Category, error) {
	query := `
		SELECT id, parent_id, name, slug, description, icon_url, image_url, level, path, position, is_active, is_featured, meta_title, meta_description, total_products, total_children, metadata, created_at, updated_at
		FROM categories WHERE id = $1 AND deleted_at IS NULL
	`
	var c domain.Category
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&c.ID, &c.ParentID, &c.Name, &c.Slug, &c.Description, &c.IconURL, &c.ImageURL,
		&c.Level, &c.Path, &c.Position, &c.IsActive, &c.IsFeatured, &c.MetaTitle, &c.MetaDescription,
		&c.TotalProducts, &c.TotalChildren, &c.Metadata, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CategoryRepository) GetBySlug(ctx context.Context, slug string) (*domain.Category, error) {
	query := `
		SELECT id, parent_id, name, slug, description, icon_url, image_url, level, path, position, is_active, is_featured, meta_title, meta_description, total_products, total_children, metadata, created_at, updated_at
		FROM categories WHERE slug = $1 AND deleted_at IS NULL
	`
	var c domain.Category
	err := r.pool.QueryRow(ctx, query, slug).Scan(
		&c.ID, &c.ParentID, &c.Name, &c.Slug, &c.Description, &c.IconURL, &c.ImageURL,
		&c.Level, &c.Path, &c.Position, &c.IsActive, &c.IsFeatured, &c.MetaTitle, &c.MetaDescription,
		&c.TotalProducts, &c.TotalChildren, &c.Metadata, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

type ListCategoriesFilter struct {
	ParentID *uuid.UUID
	Level    *int
	IsActive *bool
	Sort     string
	Order   string
}

func (r *CategoryRepository) List(ctx context.Context, f ListCategoriesFilter) ([]*domain.Category, error) {
	query := `
		SELECT id, parent_id, name, slug, description, icon_url, image_url, level, path, position, is_active, is_featured, meta_title, meta_description, total_products, total_children, metadata, created_at, updated_at
		FROM categories WHERE deleted_at IS NULL
	`
	args := []interface{}{}
	n := 1
	if f.ParentID != nil {
		query += fmt.Sprintf(` AND (parent_id IS NOT DISTINCT FROM $%d)`, n)
		args = append(args, f.ParentID)
		n++
	}
	if f.Level != nil {
		query += fmt.Sprintf(` AND level = $%d`, n)
		args = append(args, *f.Level)
		n++
	}
	if f.IsActive != nil {
		query += fmt.Sprintf(` AND is_active = $%d`, n)
		args = append(args, *f.IsActive)
		n++
	}
	orderBy := "position ASC, name ASC"
	if f.Sort != "" {
		switch f.Sort {
		case "name":
			orderBy = "name " + orderDir(f.Order)
		case "position", "sort_order":
			orderBy = "position " + orderDir(f.Order)
		}
	}
	query += ` ORDER BY ` + orderBy
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*domain.Category
	for rows.Next() {
		var c domain.Category
		err := rows.Scan(
			&c.ID, &c.ParentID, &c.Name, &c.Slug, &c.Description, &c.IconURL, &c.ImageURL,
			&c.Level, &c.Path, &c.Position, &c.IsActive, &c.IsFeatured, &c.MetaTitle, &c.MetaDescription,
			&c.TotalProducts, &c.TotalChildren, &c.Metadata, &c.CreatedAt, &c.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		list = append(list, &c)
	}
	return list, rows.Err()
}

func orderDir(o string) string {
	if o == "desc" {
		return "DESC"
	}
	return "ASC"
}

// ListRoots returns top-level categories (parent_id IS NULL) for building tree.
func (r *CategoryRepository) ListRoots(ctx context.Context, activeOnly bool) ([]*domain.Category, error) {
	query := `
		SELECT id, parent_id, name, slug, description, icon_url, image_url, level, path, position, is_active, is_featured, meta_title, meta_description, total_products, total_children, metadata, created_at, updated_at
		FROM categories WHERE parent_id IS NULL AND deleted_at IS NULL
	`
	if activeOnly {
		query += ` AND is_active = TRUE`
	}
	query += ` ORDER BY position ASC, name ASC`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*domain.Category
	for rows.Next() {
		var c domain.Category
		err := rows.Scan(
			&c.ID, &c.ParentID, &c.Name, &c.Slug, &c.Description, &c.IconURL, &c.ImageURL,
			&c.Level, &c.Path, &c.Position, &c.IsActive, &c.IsFeatured, &c.MetaTitle, &c.MetaDescription,
			&c.TotalProducts, &c.TotalChildren, &c.Metadata, &c.CreatedAt, &c.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		list = append(list, &c)
	}
	return list, rows.Err()
}

func (r *CategoryRepository) ListChildren(ctx context.Context, parentID uuid.UUID, activeOnly bool) ([]*domain.Category, error) {
	query := `
		SELECT id, parent_id, name, slug, description, icon_url, image_url, level, path, position, is_active, is_featured, meta_title, meta_description, total_products, total_children, metadata, created_at, updated_at
		FROM categories WHERE parent_id = $1 AND deleted_at IS NULL
	`
	args := []interface{}{parentID}
	if activeOnly {
		query += ` AND is_active = TRUE`
	}
	query += ` ORDER BY position ASC, name ASC`
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*domain.Category
	for rows.Next() {
		var c domain.Category
		err := rows.Scan(
			&c.ID, &c.ParentID, &c.Name, &c.Slug, &c.Description, &c.IconURL, &c.ImageURL,
			&c.Level, &c.Path, &c.Position, &c.IsActive, &c.IsFeatured, &c.MetaTitle, &c.MetaDescription,
			&c.TotalProducts, &c.TotalChildren, &c.Metadata, &c.CreatedAt, &c.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		list = append(list, &c)
	}
	return list, rows.Err()
}

func (r *CategoryRepository) Update(ctx context.Context, c *domain.Category) error {
	query := `
		UPDATE categories SET name = $1, description = $2, icon_url = $3, image_url = $4, position = $5, is_active = $6, is_featured = $7, meta_title = $8, meta_description = $9, updated_at = NOW()
		WHERE id = $10 AND deleted_at IS NULL
	`
	_, err := r.pool.Exec(ctx, query,
		c.Name, c.Description, c.IconURL, c.ImageURL, c.Position, c.IsActive, c.IsFeatured, c.MetaTitle, c.MetaDescription, c.ID,
	)
	return err
}

func (r *CategoryRepository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `UPDATE categories SET deleted_at = NOW(), updated_at = NOW() WHERE id = $1`, id)
	return err
}

func (r *CategoryRepository) ExistsSlug(ctx context.Context, slug string, excludeID *uuid.UUID) (bool, error) {
	query := `SELECT 1 FROM categories WHERE slug = $1 AND deleted_at IS NULL`
	args := []interface{}{slug}
	if excludeID != nil {
		query += ` AND id != $2`
		args = append(args, *excludeID)
	}
	query += ` LIMIT 1`
	var one int
	err := r.pool.QueryRow(ctx, query, args...).Scan(&one)
	if err == pgx.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}
