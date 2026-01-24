package handler

import (
	"federus/cv-ekajayateknologi/internal/model"
	"federus/cv-ekajayateknologi/internal/repository"
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	product *repository.ProductRepository
}

func NewProductHandler(product *repository.ProductRepository) *ProductHandler {
	return &ProductHandler{product: product}
}

func (ph *ProductHandler) GetAllProducts(ctx *gin.Context) {

	// --- PAGINATION ---
	pageStr := ctx.DefaultQuery("page", "1")
	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	limit := 10
	offset := (page - 1) * limit

	// --- QUERY PARAMS ---
	name := ctx.Query("name")
	categoryIDs := ctx.QueryArray("category")

	var categories []int
	for _, c := range categoryIDs {
		id, err := strconv.Atoi(c)
		if err != nil {
			ctx.JSON(400, model.ResponFailed{
				Success: false,
				Message: "invalid category id",
			})
			return
		}
		categories = append(categories, id)
	}

	products, err := ph.product.GetAllProducts(name, categories, limit, offset)
	if err != nil {
		ctx.JSON(500, model.ResponFailed{
			Success: false,
			Message: "Failed to get products",
		})
		return
	}

	if len(products) == 0 {
		ctx.JSON(404, model.ResponFailed{
			Success: false,
			Message: "product not found",
		})
		return
	}

	ctx.JSON(200, model.ResponSuccess{
		Success: true,
		Message: "Products retrieved successfully",
		Data:    products,
	})
}

func (ph *ProductHandler) GetProductById(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		ctx.JSON(400, model.ResponFailed{
			Success: false,
			Message: "invalid product id",
		})
		return
	}

	product, err := ph.product.GetProductById(id)
	if err != nil {
		ctx.JSON(500, model.ResponFailed{
			Success: false,
			Message: "Failed to get product",
		})
		fmt.Println(err)
		return
	}

	if product == nil || product.Id <= 0 {
		ctx.JSON(404, model.ResponFailed{
			Success: false,
			Message: "product not found",
		})
		return
	}

	ctx.JSON(200, model.ResponSuccess{
		Success: true,
		Message: "Product retrieved successfully",
		Data:    product,
	})
}
