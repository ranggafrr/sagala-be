package domain

import (
	"context"
	"errors"
	"sagala-be/internal/model"

	"github.com/google/uuid"
)

var (
	ErrCategoryNotFound     = errors.New("category not found")
	ErrCategoryIDRequired   = errors.New("category ID is required")
	ErrDuplicateCategory    = errors.New("category already exists")
	ErrCategoryNameRequired = errors.New("category name is required")
)

type CategoriesRepository interface {
	Create(context.Context, model.Category) error
	List(context.Context) ([]model.Category, error)
	Get(context.Context, uuid.UUID) (*model.Category, error)
	Update(context.Context, model.Category) error
	Delete(context.Context, uuid.UUID) error
}
