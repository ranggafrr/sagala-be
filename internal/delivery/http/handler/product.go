package handler

import (
	"net/http"
	"sagala-be/internal/model"
	"sagala-be/internal/usecase"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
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
		c.JSON(http.StatusBadRequest, gin.H{
			"status": http.StatusBadRequest,
			"error":  err.Error()})
		return
	}

	product := model.Product{
		Code:           request.Code,
		Name:           request.Name,
		Category:       request.Category,
		BasePrice:      request.BasePrice,
		SellingPrice:   request.SellingPrice,
		ProviderStatus: request.ProviderStatus,
		IsActive:       request.IsActive,
		CreatedBy:      request.CreatedBy,
	}

	if err := h.ProductUsecase.CreateProduct(c.Request.Context(), product); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": http.StatusInternalServerError, "error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"status":  http.StatusCreated,
		"message": "Data Successfully Created",
	})
}

func (h *ProductHandler) ListProducts(c *gin.Context) {
	products, err := h.ProductUsecase.ListProducts(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": http.StatusInternalServerError,
			"error":  err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "successfully retrieved data",
		"items":   products,
	})
}

func (h *ProductHandler) GetProduct(c *gin.Context) {
	productID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status": http.StatusBadRequest,
			"error":  "invalid product id",
		})
		return
	}

	product, err := h.ProductUsecase.GetProduct(
		c.Request.Context(),
		productID,
	)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status": http.StatusNotFound,
			"error":  err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "successfully retrieved data",
		"items":   product,
	})
}

func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	productID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status": http.StatusBadRequest,
			"error":  "invalid product id",
		})
		return
	}

	var request model.UpdateProductRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status": http.StatusBadRequest,
			"error":  err.Error(),
		})
		return
	}

	product, err := h.ProductUsecase.GetProduct(
		c.Request.Context(),
		productID,
	)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status": http.StatusNotFound,
			"error":  err.Error(),
		})
		return
	}

	product.Code = request.Code
	product.Name = request.Name
	product.Category = request.Category
	product.BasePrice = request.BasePrice
	product.SellingPrice = request.SellingPrice
	product.ProviderStatus = request.ProviderStatus
	product.IsActive = request.IsActive
	product.UpdatedBy = request.UpdatedBy

	if err := h.ProductUsecase.UpdateProduct(
		c.Request.Context(),
		*product,
	); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": http.StatusInternalServerError,
			"error":  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "Data Successfully Updated",
	})
}

func (h *ProductHandler) DeleteProduct(c *gin.Context) {
	productID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status": http.StatusBadRequest,
			"error":  "invalid product id",
		})
		return
	}

	if err := h.ProductUsecase.DeleteProduct(
		c.Request.Context(),
		productID,
	); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": http.StatusInternalServerError,
			"error":  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "Data Successfully Deleted",
	})
}
