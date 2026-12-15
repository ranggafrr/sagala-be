package repository

import (
	"context"
	"sagala-be/internal/domain"
	"sagala-be/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ProductGroupRepository struct {
	db *gorm.DB
}

func NewProductGroupRepository(db *gorm.DB) *ProductGroupRepository {
	return &ProductGroupRepository{db: db}
}

func (r *ProductGroupRepository) Create(ctx context.Context, product model.ProductGroup) error {
	return r.db.WithContext(ctx).Create(&product).Error
}

func (r *ProductGroupRepository) List(ctx context.Context) ([]model.ProductGroup, error) {
	var product []model.ProductGroup
	if err := r.db.WithContext(ctx).Find(&product).Error; err != nil {
		return nil, err
	}
	return product, nil
}

func (r *ProductGroupRepository) Get(ctx context.Context, GroupId uuid.UUID) (*model.ProductGroup, error) {
	var product model.ProductGroup
	if err := r.db.WithContext(ctx).First(&product, "id = ?", GroupId).Error; err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *ProductGroupRepository) Update(ctx context.Context, product model.ProductGroup) error {
	return r.db.WithContext(ctx).Save(&product).Error
}

func (r *ProductGroupRepository) Delete(ctx context.Context, productGroupId uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&model.ProductGroup{}, "id = ?", productGroupId)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrProductNotFound
	}

	return nil
}
