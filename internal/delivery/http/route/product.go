package route

import (
	"sagala-be/internal/delivery/http/handler"

	"github.com/gin-gonic/gin"
)

func RegisterProductRoutes(
	v1 *gin.RouterGroup,
	productHandler *handler.ProductHandler,
) {
	products := v1.Group("/products")

	products.POST("", productHandler.CreateProduct)
	products.GET("", productHandler.ListProducts)
	products.GET("/:id", productHandler.GetProduct)
	products.PUT("/:id", productHandler.UpdateProduct)
	products.DELETE("/:id", productHandler.DeleteProduct)
}
