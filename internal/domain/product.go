package domain

import (
	"context"
	"errors"
	"sagala-be/internal/model"
	"time"
)

type Product struct {
	ID           int64     `db:"id"`
	Code         string    `db:"code"`
	Name         string    `db:"name"`
	Category     string    `db:"category"`
	Nominal      int64     `db:"nominal"`
	SellingPrice int64     `db:"selling_price"`
	AdminFee     int64     `db:"admin_fee"`
	IsActive     bool      `db:"is_active"`
	CreatedBy    string    `db:"created_by"`
	CreatedAt    time.Time `db:"created_at"`
	UpdatedBy    string    `db:"updated_by"`
	UpdatedAt    time.Time `db:"updated_at"`
}

var (
	ErrProductNotFound  = errors.New("product tidak ditemukan")
	ErrInvalidProduct   = errors.New("product wajib diisi")
	ErrDuplicateProduct = errors.New("product tersebut sudah ada")
)

type ProductRepository interface {
	Create(context.Context, model.Product) error
	List(context.Context) ([]model.Product, error)
	Get(context.Context, string) (*model.Product, error)
	Update(context.Context, model.Product) error
	Delete(context.Context, string) error
}
