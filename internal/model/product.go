package model

import (
	"time"

	"github.com/google/uuid"
)

type Product struct {
	ID             uuid.UUID `gorm:"column:product_id;type:uuid;primaryKey"`
	Code           string    `gorm:"column:code;size:100;not null"`
	Name           string    `gorm:"column:name;size:100;not null"`
	Category       string    `gorm:"column:category;size:100;not null"`
	BasePrice      int64     `gorm:"column:base_price"`
	SellingPrice   int64     `gorm:"column:selling_price"`
	ProviderStatus string    `gorm:"column:provider_status"`
	IsActive       bool      `gorm:"column:is_active"`
	CreatedBy      string    `gorm:"column:created_by;size:100"`
	UpdatedBy      string    `gorm:"column:updated_by;size:100"`
	CreatedAt      time.Time `gorm:"column:created_at"`
	UpdatedAt      time.Time `gorm:"column:updated_at"`
}

type CreateProductRequest struct {
	Code           string `json:"code"`
	Name           string `json:"name"`
	Category       string `json:"category"`
	BasePrice      int64  `json:"base_price"`
	SellingPrice   int64  `json:"selling_price"`
	ProviderStatus string `json:"provider_status"`
	IsActive       bool   `json:"is_active"`
	CreatedBy      string `json:"created_by"`
}

type UpdateProductRequest struct {
	Code           string `json:"code"`
	Name           string `json:"name"`
	Category       string `json:"category"`
	SellingPrice   int64  `json:"selling_price"`
	ProviderStatus string `json:"provider_status"`
	BasePrice      int64  `json:"base_price"`
	IsActive       bool   `json:"is_active"`
	UpdatedBy      string `json:"updated_by"`
}
type ProductResponse struct {
	Product_id   uuid.UUID `json:"product_id"`
	Code         string    `json:"code"`
	Name         string    `json:"name"`
	Category     string    `json:"category"`
	SellingPrice int64     `json:"selling_price"`
	BasePrice    int64     `json:"base_price"`
	IsActive     bool      `json:"is_active"`
	CreatedBy    string    `json:"created_by,omitempty"`
	UpdatedBy    string    `json:"updated_by,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
