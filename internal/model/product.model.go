package model

import "time"

type Product struct {
	Id    int     `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

type ProductDetail struct {
	Id            int     `json:"id"`
	Name          string  `json:"name"`
	Price         float64 `json:"price"`
	Description   string  `json:"description"`
	StockQuantity int     `json:"stock_quantity"`
	CreatedAt     time.Time  `json:"created_at"`
}
