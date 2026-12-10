package repository

import (
	"context"
	"sagala-be/internal/domain"
	"sagala-be/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ProductRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) Create(ctx context.Context, product model.Product) error {
	return r.db.WithContext(ctx).Create(&product).Error
}

func (r *ProductRepository) List(ctx context.Context) ([]model.Product, error) {
	var product []model.Product
	if err := r.db.WithContext(ctx).Find(&product).Error; err != nil {
		return nil, err
	}
	return product, nil
}

func (r *ProductRepository) Get(ctx context.Context, productID uuid.UUID) (*model.Product, error) {
	var product model.Product
	if err := r.db.WithContext(ctx).First(&product, "product_id = ?", productID).Error; err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *ProductRepository) Update(ctx context.Context, product model.Product) error {
	return r.db.WithContext(ctx).Save(&product).Error
}

func (r *ProductRepository) Delete(ctx context.Context, productID uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&model.Product{}, "product_id = ?", productID)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrProductNotFound
	}

	return nil
}
