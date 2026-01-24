package repository

import (
	"context"
	"errors"
	"federus/cv-ekajayateknologi/internal/model"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductRepository struct {
	db *pgxpool.Pool
}

func NewProductRepository(db *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{db: db}
}

func (pr *ProductRepository) GetAllProducts(
	name string,
	categoryIDs []int,
	limit, offset int,
) ([]model.Product, error) {

	sql := `SELECT p.id, p.name, p.price FROM product p`

	args := []interface{}{}
	argIdx := 1
	conditions := []string{}

	// --- FILTER NAME ---
	if strings.TrimSpace(name) != "" {
		conditions = append(conditions, fmt.Sprintf("p.name ILIKE $%d", argIdx))
		args = append(args, "%"+name+"%")
		argIdx++
	}

	// --- FILTER CATEGORY ---
	if len(categoryIDs) > 0 {
		placeholders := make([]string, len(categoryIDs))
		for i, id := range categoryIDs {
			placeholders[i] = fmt.Sprintf("$%d", argIdx)
			args = append(args, id)
			argIdx++
		}

		conditions = append(conditions, fmt.Sprintf(`
			p.id IN (
				SELECT pc.id_product
				FROM product_category pc
				WHERE pc.id_category IN (%s)
				GROUP BY pc.id_product
				HAVING COUNT(DISTINCT pc.id_category) = %d
			)
		`, strings.Join(placeholders, ","), len(categoryIDs)))
	}

	// --- APPLY WHERE ---
	if len(conditions) > 0 {
		sql += " WHERE " + strings.Join(conditions, " AND ")
	}

	// --- PAGINATION ---
	sql += ` ORDER BY p.name ASC`
	sql += fmt.Sprintf(" LIMIT $%d OFFSET $%d", argIdx, argIdx+1)
	args = append(args, limit, offset)

	rows, err := pr.db.Query(context.Background(), sql, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query products: %w", err)
	}
	defer rows.Close()

	var products []model.Product
	for rows.Next() {
		var product model.Product
		if err := rows.Scan(&product.Id, &product.Name, &product.Price); err != nil {
			return nil, fmt.Errorf("failed to scan product: %w", err)
		}
		products = append(products, product)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return products, nil
}

func (pr *ProductRepository) GetProductById(id int) (*model.ProductDetail, error) {

	sql := `SELECT id, name, price, description, stock_quantity, created_at FROM product WHERE id = $1`
	row := pr.db.QueryRow(context.Background(), sql, id)

	var product model.ProductDetail
	err := row.Scan(&product.Id, &product.Name, &product.Price, &product.Description, &product.StockQuantity, &product.CreatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to scan product: %w", err)
	}
	
	return &product, nil
}
