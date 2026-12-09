package handler

import (
	"net/http"
	"sagala-be/internal/model"
	"sagala-be/internal/usecase"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	ProductUsecase *usecase.ProductUsecase
}

func NewProductHandler(productUsecase *usecase.ProductUsecase) *ProductHandler {
	return &ProductHandler{
		ProductUsecase: productUsecase,
	}
}

func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var request model.CreateProductRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	product := model.Product{
		Code:         request.Code,
		Name:         request.Name,
		Category:     request.Category,
		BasePrice:    request.BasePrice,
		SellingPrice: request.SellingPrice,
		IsActive:     request.IsActive,
		CreatedBy:    request.CreatedBy,
	}

	if err := h.ProductUsecase.CreateProduct(c.Request.Context(), product); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"message": "produk berhasil dibuat",
	})
}
