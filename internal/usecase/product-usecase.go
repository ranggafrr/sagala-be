package usecase

import (
	"context"
	"sagala-be/internal/domain"
	"sagala-be/internal/model"
	"strings"

	"github.com/google/uuid"
)

type ProductUsecase struct {
	productRepository domain.ProductRepository
}

func NewProductUsecase(productRepository domain.ProductRepository) *ProductUsecase {
	return &ProductUsecase{
		productRepository: productRepository,
	}
}

func (u *ProductUsecase) CreateProduct(
	ctx context.Context,
	product model.Product,
) error {
	if strings.TrimSpace(product.Code) == "" {
		return domain.ErrProductCodeRequired
	}

	if strings.TrimSpace(product.Name) == "" {
		return domain.ErrProductNameRequired
	}

	if product.BasePrice <= 0 {
		return domain.ErrBasePriceInvalid
	}

	if product.SellingPrice < 0 {
		return domain.ErrSellingPriceInvalid
	}

	id, err := uuid.NewV7()
	if err != nil {
		return err
	}

	product.ID = id

	return u.productRepository.Create(ctx, product)
}
func (u *ProductUsecase) ListProducts(ctx context.Context) ([]model.Product, error) {
	return u.productRepository.List(ctx)
}
func (u *ProductUsecase) GetProduct(
	ctx context.Context,
	productID uuid.UUID,
) (*model.Product, error) {
	if productID == uuid.Nil {
		return nil, domain.ErrProductIDRequired
	}

	return u.productRepository.Get(ctx, productID)
}

func (u *ProductUsecase) UpdateProduct(
	ctx context.Context,
	product model.Product,
) error {
	if strings.TrimSpace(product.Code) == "" {
		return domain.ErrProductCodeRequired
	}

	if strings.TrimSpace(product.Name) == "" {
		return domain.ErrProductNameRequired
	}

	if product.BasePrice <= 0 {
		return domain.ErrBasePriceInvalid
	}

	if product.SellingPrice < 0 {
		return domain.ErrSellingPriceInvalid
	}

	return u.productRepository.Update(ctx, product)
}

func (u *ProductUsecase) DeleteProduct(
	ctx context.Context,
	productID uuid.UUID,
) error {
	if productID == uuid.Nil {
		return domain.ErrProductIDRequired
	}

	return u.productRepository.Delete(ctx, productID)
}
