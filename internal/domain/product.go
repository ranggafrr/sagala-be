package domain

import (
	"context"
	"errors"
	"sagala-be/internal/model"
)

var (
	ErrProductNotFound     = errors.New("product tidak ditemukan")
	ErrDuplicateProduct    = errors.New("product tersebut sudah ada")
	ErrProductCodeRequired = errors.New("kode produk wajib diisi")
	ErrProductNameRequired = errors.New("nama produk wajib diisi")
	ErrBasePriceInvalid    = errors.New("harga dasar harus lebih dari 0")
	ErrSellingPriceInvalid = errors.New("harga jual tidak boleh negatif")
)

type ProductRepository interface {
	Create(context.Context, model.Product) error
	List(context.Context) ([]model.Product, error)
	Get(context.Context, string) (*model.Product, error)
	Update(context.Context, model.Product) error
	Delete(context.Context, string) error
}
