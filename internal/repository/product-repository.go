package repostitory

import "gorm.io/gorm"

type ProductRepository struct {
	db *gorm.DB
}

