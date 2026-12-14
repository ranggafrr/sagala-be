package route

import (
	"sagala-be/internal/delivery/http/handler"

	"github.com/gin-gonic/gin"
)

func RegisterCategoryRoutes(
	v1 *gin.RouterGroup,
	CategoryHandler *handler.CategoryHandler,
) {
	categories := v1.Group("/categories")

	categories.POST("", CategoryHandler.CreateCategory)
	categories.GET("", CategoryHandler.ListCategories)
	categories.GET("/:categoryId", CategoryHandler.GetCategory)
	categories.PUT("/:categoryId", CategoryHandler.UpdateCategory)
	categories.DELETE("/:categoryId", CategoryHandler.DeleteCategory)
}
