package model

import (
	"time"

	"github.com/google/uuid"
)

type ProductGroup struct {
	ID        uuid.UUID `gorm:"column:id;type:uuid;primaryKey"`
	Name      string    `gorm:"column:name;size:100;not null"`
	Category  uuid.UUID `gorm:"column:category;type:uuid;not null"`
	Image     string    `gorm:"column:image"`
	Banner    string    `gorm:"column:banner"`
	IsActive  bool      `gorm:"column:is_active"`
	CreatedBy string    `gorm:"column:created_by;size:100"`
	UpdatedBy string    `gorm:"column:updated_by;size:100"`
	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

type CreateProductGroupRequest struct {
	Name      string    `json:"name"`
	Category  uuid.UUID `json:"category"`
	Image     string    `json:"image"`
	Banner    string    `json:"banner"`
	IsActive  bool      `json:"is_active"`
	CreatedBy string    `json:"created_by"`
}

type UpdateProductGroupRequest struct {
	Name      string    `json:"name"`
	Category  uuid.UUID `json:"category"`
	Image     string    `json:"image"`
	Banner    string    `json:"banner"`
	IsActive  bool      `json:"is_active"`
	UpdatedBy string    `json:"updated_by"`
}
type ProductGroupResponse struct {
	GroupId   uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Category  string    `json:"category"`
	Image     string    `json:"image"`
	Banner    string    `json:"banner"`
	IsActive  bool      `json:"is_active"`
	CreatedBy string    `json:"created_by,omitempty"`
	UpdatedBy string    `json:"updated_by,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
