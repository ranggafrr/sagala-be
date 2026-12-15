package route

import (
	"sagala-be/internal/delivery/http/handler"

	"github.com/gin-gonic/gin"
)

func RegisterProductGroupRoutes(
	v1 *gin.RouterGroup,
	productGroupHandler *handler.ProductGroupHandler,
) {
	products := v1.Group("/product-groups")

	products.POST("", productGroupHandler.CreateProductGroup)
	products.GET("", productGroupHandler.ListProductGroups)
	products.GET("/:id", productGroupHandler.GetProductGroup)
	products.PUT("/:id", productGroupHandler.UpdateProductGroup)
	products.DELETE("/:id", productGroupHandler.DeleteProductGroup)
}
