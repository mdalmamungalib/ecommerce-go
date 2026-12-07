package repo

import (
	"database/sql"
	"ecommerce/domain"
	"ecommerce/product"
	"fmt"

	"github.com/jmoiron/sqlx"
)

type ProductRepo interface {
	product.ProductRepo
}

type productRepo struct {
	db *sqlx.DB
}

func NewProductRepo(db *sqlx.DB) ProductRepo {
	return &productRepo{
		db: db,
	}
}

// Create creates a new product in PostgreSQL.
func (r *productRepo) Create(p domain.Product) (*domain.Product, error) {
	query := `
		INSERT INTO products (
			title,
			description,
			price,
			img_url
		)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`

	err := r.db.QueryRow(
		query,
		p.Title,
		p.Description,
		p.Price,
		p.ImgUrl,
	).Scan(&p.ID)

	if err != nil {
		return nil, fmt.Errorf("create product: %w", err)
	}

	return &p, nil
}

// Get retrieves a product by ID.
func (r *productRepo) Get(productID int) (*domain.Product, error) {
	var p domain.Product

	query := `
		SELECT id, title, description, price, img_url
		FROM products
		WHERE id = $1
	`

	err := r.db.Get(&p, query, productID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get product: %w", err)
	}

	return &p, nil
}

// List retrieves all products.
func (r *productRepo) List(page, limit int64) ([]*domain.Product, error) {
	offset := ((page - 1) * limit) + 1

	products := make([]*domain.Product, 0)

	query := `
		SELECT 
		id, 
		title, 
		description, 
		price, 
		img_url
		FROM products
		ORDER BY id
		LIMIT $1
		OFFSET $2
	`

	err := r.db.Select(&products, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}

	return products, nil
}

// Update updates an existing product.
func (r *productRepo) Update(p domain.Product) (*domain.Product, error) {
	query := `
		UPDATE products
		SET title = $1,
			description = $2,
			price = $3,
			img_url = $4
		WHERE id = $5
		RETURNING id
	`

	err := r.db.QueryRow(
		query,
		p.Title,
		p.Description,
		p.Price,
		p.ImgUrl,
		p.ID,
	).Scan(&p.ID)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("update product: %w", err)
	}

	return &p, nil
}

// Delete deletes a product by ID.
func (r *productRepo) Delete(productID int) error {
	query := `
		DELETE FROM products
		WHERE id = $1
	`

	result, err := r.db.Exec(query, productID)
	if err != nil {
		return fmt.Errorf("delete product: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check deleted product: %w", err)
	}

	if affected == 0 {
		return fmt.Errorf("product with ID %d not found", productID)
	}

	return nil
}
