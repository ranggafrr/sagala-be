package handler

import (
	"net/http"
	"sagala-be/internal/model"
	"sagala-be/internal/usecase"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ProductGroupHandler struct {
	ProductGroupUsecase *usecase.ProductGroupUsecase
}

func NewProductGroupHandler(productGroupUsecase *usecase.ProductGroupUsecase) *ProductGroupHandler {
	return &ProductGroupHandler{
		ProductGroupUsecase: productGroupUsecase,
	}
}

func (h *ProductGroupHandler) CreateProductGroup(c *gin.Context) {
	var request model.CreateProductGroupRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status": http.StatusBadRequest,
			"error":  err.Error()})
		return
	}

	productGroup := model.ProductGroup{
		Name:      request.Name,
		Category:  request.Category,
		Image:     request.Image,
		Banner:    request.Banner,
		IsActive:  request.IsActive,
		CreatedBy: request.CreatedBy,
	}

	if err := h.ProductGroupUsecase.CreateProductGroup(c.Request.Context(), productGroup); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": http.StatusInternalServerError, "error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"status":  http.StatusCreated,
		"message": "Data Successfully Created",
	})
}

func (h *ProductGroupHandler) ListProductGroups(c *gin.Context) {
	products, err := h.ProductGroupUsecase.ListProductGroups(c.Request.Context())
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

func (h *ProductGroupHandler) GetProductGroup(c *gin.Context) {
	productID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status": http.StatusBadRequest,
			"error":  "invalid product group id",
		})
		return
	}

	product, err := h.ProductGroupUsecase.GetProductGroup(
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

func (h *ProductGroupHandler) UpdateProductGroup(c *gin.Context) {
	productID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status": http.StatusBadRequest,
			"error":  "invalid product id",
		})
		return
	}

	var request model.UpdateProductGroupRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status": http.StatusBadRequest,
			"error":  err.Error(),
		})
		return
	}

	product, err := h.ProductGroupUsecase.GetProductGroup(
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

	product.Name = request.Name
	product.Category = request.Category
	product.Image = request.Image
	product.Banner = request.Banner
	product.IsActive = request.IsActive
	product.UpdatedBy = request.UpdatedBy

	if err := h.ProductGroupUsecase.UpdateProductGroup(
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

func (h *ProductGroupHandler) DeleteProductGroup(c *gin.Context) {
	productID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status": http.StatusBadRequest,
			"error":  "invalid product id",
		})
		return
	}

	if err := h.ProductGroupUsecase.DeleteProductGroup(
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
