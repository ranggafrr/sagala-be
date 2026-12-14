package model

import (
	"time"

	"github.com/google/uuid"
)

type Category struct {
	CategoryId uuid.UUID `gorm:"column:category_id;type:uuid;primaryKey"`
	Name       string    `gorm:"column:name;size:100;not null"`
	IsActive   bool      `gorm:"column:is_active"`
	CreatedBy  string    `gorm:"column:created_by;size:100"`
	UpdatedBy  string    `gorm:"column:updated_by;size:100"`
	CreatedAt  time.Time `gorm:"column:created_at"`
	UpdatedAt  time.Time `gorm:"column:updated_at"`
}

type CreateCategoryRequest struct {
	Name      string `json:"name"`
	IsActive  bool   `json:"is_active"`
	CreatedBy string `json:"created_by"`
}

type UpdateCategoryRequest struct {
	Name      string `json:"name"`
	IsActive  bool   `json:"is_active"`
	UpdatedBy string `json:"updated_by"`
}
type CategoryResponse struct {
	ID        uuid.UUID `json:"category_id"`
	IsActive  bool      `json:"is_active"`
	CreatedBy string    `json:"created_by,omitempty"`
	UpdatedBy string    `json:"updated_by,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
