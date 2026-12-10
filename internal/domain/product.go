package domain

import (
	"context"
	"errors"
	"sagala-be/internal/model"

	"github.com/google/uuid"
)

var (
	ErrProductNotFound     = errors.New("product tidak ditemukan")
	ErrProductIDRequired   = errors.New("product id wajib diisi")
	ErrDuplicateProduct    = errors.New("product tersebut sudah ada")
	ErrProductCodeRequired = errors.New("kode produk wajib diisi")
	ErrProductNameRequired = errors.New("nama produk wajib diisi")
	ErrBasePriceInvalid    = errors.New("harga dasar harus lebih dari 0")
	ErrSellingPriceInvalid = errors.New("harga jual tidak boleh negatif")
)

type ProductRepository interface {
	Create(context.Context, model.Product) error
	List(context.Context) ([]model.Product, error)
	Get(context.Context, uuid.UUID) (*model.Product, error)
	Update(context.Context, model.Product) error
	Delete(context.Context, uuid.UUID) error
}
