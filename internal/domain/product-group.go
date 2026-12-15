package domain

import (
	"context"
	"errors"
	"sagala-be/internal/model"

	"github.com/google/uuid"
)

var (
	ErrProductGroupNotFound     = errors.New("group product not found")
	ErrProductGroupIDRequired   = errors.New("The product group ID field is mandatory.")
	ErrDuplicateProductGroup    = errors.New("The group's products already exist.")
	ErrProductGroupCategory     = errors.New("A product group category must be selected")
	ErrProductGroupNameRequired = errors.New("The product group name is a required field.")
)

type ProductGroupRepository interface {
	Create(context.Context, model.ProductGroup) error
	List(context.Context) ([]model.ProductGroup, error)
	Get(context.Context, uuid.UUID) (*model.ProductGroup, error)
	Update(context.Context, model.ProductGroup) error
	Delete(context.Context, uuid.UUID) error
}
