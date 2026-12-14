package usecase

import (
	"context"
	"sagala-be/internal/domain"
	"sagala-be/internal/model"
	"strings"

	"github.com/google/uuid"
)

type CategoryUsecase struct {
	categoryRepository domain.CategoriesRepository
}

func NewCategoryUsecase(categoryRepository domain.CategoriesRepository) *CategoryUsecase {
	return &CategoryUsecase{
		categoryRepository: categoryRepository,
	}
}

func (u *CategoryUsecase) CreateCategory(
	ctx context.Context,
	category model.Category,
) error {

	if strings.TrimSpace(category.Name) == "" {
		return domain.ErrCategoryNameRequired
	}
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}

	category.CategoryId = id

	return u.categoryRepository.Create(ctx, category)
}
func (u *CategoryUsecase) ListCategories(ctx context.Context) ([]model.Category, error) {
	return u.categoryRepository.List(ctx)
}
func (u *CategoryUsecase) GetCategory(
	ctx context.Context,
	categoryID uuid.UUID,
) (*model.Category, error) {
	if categoryID == uuid.Nil {
		return nil, domain.ErrCategoryIDRequired
	}

	return u.categoryRepository.Get(ctx, categoryID)
}

func (u *CategoryUsecase) UpdateCategory(
	ctx context.Context,
	category model.Category,
) error {

	if strings.TrimSpace(category.Name) == "" {
		return domain.ErrCategoryNameRequired
	}

	return u.categoryRepository.Update(ctx, category)
}

func (u *CategoryUsecase) DeleteCategory(
	ctx context.Context,
	categoryID uuid.UUID,
) error {
	if categoryID == uuid.Nil {
		return domain.ErrCategoryIDRequired
	}

	return u.categoryRepository.Delete(ctx, categoryID)
}
