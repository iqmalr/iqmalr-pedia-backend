package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/domain"
	"gorm.io/gorm"
)

type VendorRepository struct {
	db *gorm.DB
}

func NewVendorRepository(db *gorm.DB) *VendorRepository {
	return &VendorRepository{db: db}
}

type ListFilters struct {
	Search string
	Status string
	Sort   string
	Order  string
	Offset int
	Limit  int
}

func (r *VendorRepository) Create(ctx context.Context, v *domain.VendorStore) error {
	return r.db.WithContext(ctx).Create(v).Error
}

func (r *VendorRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.VendorStore, error) {
	var v domain.VendorStore
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&v).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &v, nil
}

func (r *VendorRepository) GetBySlug(ctx context.Context, slug string) (*domain.VendorStore, error) {
	var v domain.VendorStore
	err := r.db.WithContext(ctx).Where("slug = ?", slug).First(&v).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &v, nil
}

func (r *VendorRepository) ExistsByOwnerID(ctx context.Context, ownerID uuid.UUID) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&domain.VendorStore{}).Where("owner_id = ?", ownerID).Count(&n).Error
	return n > 0, err
}

func (r *VendorRepository) SlugExists(ctx context.Context, slug string) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&domain.VendorStore{}).Where("slug = ?", slug).Count(&n).Error
	return n > 0, err
}

func (r *VendorRepository) List(ctx context.Context, f ListFilters) ([]domain.VendorStore, int64, error) {
	q := r.db.WithContext(ctx).Model(&domain.VendorStore{})

	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if f.Search != "" {
		pat := "%" + f.Search + "%"
		q = q.Where("name ILIKE ?", pat)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	sortCol := f.Sort
	if sortCol == "" {
		sortCol = "created_at"
	}
	ord := f.Order
	if ord != "asc" && ord != "desc" {
		ord = "desc"
	}
	q = q.Order(sortCol + " " + ord)

	var rows []domain.VendorStore
	if err := q.Offset(f.Offset).Limit(f.Limit).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}
