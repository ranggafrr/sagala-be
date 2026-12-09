package usecase

import (
	"context"
	"sagala-be/internal/domain"
	"sagala-be/internal/model"
	"strings"
)

type ProductUsecase struct {
	productRepository domain.ProductRepository
}

func NewProductUsecase(productRepository domain.ProductRepository) *ProductUsecase {
	return &ProductUsecase{
		productRepository: productRepository,
	}
}

func (u *ProductUsecase) CreateProduct(ctx context.Context, product model.Product) error {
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

	return u.productRepository.Create(ctx, product)
}
