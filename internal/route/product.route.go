package route

import (
	"federus/cv-ekajayateknologi/internal/handler"
	"federus/cv-ekajayateknologi/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func InitProductRouter(app *gin.Engine, db *pgxpool.Pool) {
	productRouter := app.Group("/api/products")
	productRepository := repository.NewProductRepository(db)
	productHandler := handler.NewProductHandler(productRepository)

	productRouter.GET("/", productHandler.GetAllProducts)
	productRouter.GET("/:id", productHandler.GetProductById)
}
