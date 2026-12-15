package main

import (
	"log"

	"sagala-be/internal/delivery/http/handler"
	"sagala-be/internal/delivery/http/route"
	"sagala-be/internal/platform/config"
	"sagala-be/internal/platform/database"
	"sagala-be/internal/repository"
	"sagala-be/internal/usecase"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := database.ConnectPostgres(cfg)
	if err != nil {
		log.Fatal(err)
	}

	productRepository := repository.NewProductRepository(db)
	productUsecase := usecase.NewProductUsecase(productRepository)
	productHandler := handler.NewProductHandler(productUsecase)
	categoryRepository := repository.NewCategoryRepository(db)
	categoryUsecase := usecase.NewCategoryUsecase(categoryRepository)
	categoryHandler := handler.NewCategoryHandler(categoryUsecase)
	productGroupRepository := repository.NewProductGroupRepository(db)
	productGroupUsecase := usecase.NewProductGroupUsecase(productGroupRepository)
	productGroupHandler := handler.NewProductGroupHandler(productGroupUsecase)

	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":   "ok",
			"database": "connected",
		})
	})

	v1 := router.Group("/v1")
	route.RegisterProductRoutes(v1, productHandler)
	route.RegisterCategoryRoutes(v1, categoryHandler)
	route.RegisterProductGroupRoutes(v1, productGroupHandler)

	log.Printf("server running on port %s", cfg.AppPort)

	if err := router.Run(":" + cfg.AppPort); err != nil {
		log.Fatal(err)
	}
}
