package main

import (
	"api/internal/controller"
	"api/internal/db"
	"api/internal/middleware"
	"api/internal/repository"
	"api/internal/usecase"
	"api/internal/util"

	"github.com/gin-gonic/gin"
)

func main() {
	logger := util.NewAsyncLogger()
	defer logger.Sync()

	server := gin.New()
	dbConnection, err := db.Connect(logger)
	if err != nil {
		panic(err)
	}
	defer dbConnection.Close()

	server.Use(gin.Recovery())
	server.Use(middleware.ZapLogger(logger))

	// repository
	productRepository := repository.NewProductRepository(dbConnection)

	// usecase
	productUsecase := usecase.NewProductUsecase(productRepository)

	// controller
	productCotroller := controller.NewProductController(productUsecase)

	server.GET("/ping", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{
			"message": "pong",
		})
	})

	server.POST("/product", productCotroller.CreateProduct)
	server.GET("/products", productCotroller.GetProducts)
	server.GET("/product/:id", productCotroller.GetProductById)
	server.PUT("/product/:id", productCotroller.UpdateProduct)
	server.DELETE("/product/:id", productCotroller.DeleteProduct)

	server.Run(":8000")
}
