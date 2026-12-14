package repository

import (
	"context"
	"sagala-be/internal/domain"
	"sagala-be/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CategoryRepository struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func (r *CategoryRepository) Create(ctx context.Context, category model.Category) error {
	return r.db.WithContext(ctx).Create(&category).Error
}

func (r *CategoryRepository) List(ctx context.Context) ([]model.Category, error) {
	var category []model.Category
	if err := r.db.WithContext(ctx).Find(&category).Error; err != nil {
		return nil, err
	}
	return category, nil
}

func (r *CategoryRepository) Get(ctx context.Context, CategoryID uuid.UUID) (*model.Category, error) {
	var category model.Category
	if err := r.db.WithContext(ctx).First(&category, "category_id = ?", CategoryID).Error; err != nil {
		return nil, err
	}
	return &category, nil
}

func (r *CategoryRepository) Update(ctx context.Context, category model.Category) error {
	return r.db.WithContext(ctx).Save(&category).Error
}

func (r *CategoryRepository) Delete(ctx context.Context, CategoryID uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&model.Category{}, "category_id = ?", CategoryID)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrProductNotFound
	}

	return nil
}
