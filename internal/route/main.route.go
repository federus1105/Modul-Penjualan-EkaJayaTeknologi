package route

import (
	"federus/cv-ekajayateknologi/internal/model"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func InitRouter(app *gin.Engine, db *pgxpool.Pool) {
	// utils.InitValidator()

	// --- ROUTE ---
	InitProductRouter(app, db)

	app.NoRoute(func(ctx *gin.Context) {
		ctx.JSON(404, model.ResponFailed{
			Success: false,
			Message: "Route Not Found, Try Again!",
		})
	})

}
