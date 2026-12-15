package usecase

import (
	"context"
	"sagala-be/internal/domain"
	"sagala-be/internal/model"
	"strings"

	"github.com/google/uuid"
)

type ProductGroupUsecase struct {
	productGroupRepository domain.ProductGroupRepository
}

func NewProductGroupUsecase(productGroupRepository domain.ProductGroupRepository) *ProductGroupUsecase {
	return &ProductGroupUsecase{
		productGroupRepository: productGroupRepository,
	}
}

func (u *ProductGroupUsecase) CreateProductGroup(
	ctx context.Context,
	productGroup model.ProductGroup,
) error {

	if strings.TrimSpace(productGroup.Name) == "" {
		return domain.ErrProductGroupNameRequired
	}
	if productGroup.Category == uuid.Nil {
		return domain.ErrProductGroupCategory
	}

	id, err := uuid.NewV7()
	if err != nil {
		return err
	}

	productGroup.ID = id

	return u.productGroupRepository.Create(ctx, productGroup)
}
func (u *ProductGroupUsecase) ListProductGroups(ctx context.Context) ([]model.ProductGroup, error) {
	return u.productGroupRepository.List(ctx)
}
func (u *ProductGroupUsecase) GetProductGroup(
	ctx context.Context,
	productID uuid.UUID,
) (*model.ProductGroup, error) {
	if productID == uuid.Nil {
		return nil, domain.ErrProductGroupIDRequired
	}

	return u.productGroupRepository.Get(ctx, productID)
}

func (u *ProductGroupUsecase) UpdateProductGroup(
	ctx context.Context,
	productGroup model.ProductGroup,
) error {
	if strings.TrimSpace(productGroup.Name) == "" {
		return domain.ErrProductGroupNameRequired
	}
	if productGroup.Category == uuid.Nil {
		return domain.ErrProductGroupCategory
	}

	return u.productGroupRepository.Update(ctx, productGroup)
}

func (u *ProductGroupUsecase) DeleteProductGroup(
	ctx context.Context,
	productID uuid.UUID,
) error {
	if productID == uuid.Nil {
		return domain.ErrProductIDRequired
	}

	return u.productGroupRepository.Delete(ctx, productID)
}
