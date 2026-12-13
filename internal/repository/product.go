package repository

import (
	"database/sql"
	"fmt"
	"shop/internal/model"
)

type ProductRepository struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) GetAll(filter model.ProductFilter) ([]model.Product, error) {
	query := `SELECT id, name, description, price, image_url, category, size, stock, created_at
	          FROM products WHERE deleted_at IS NULL`
	args := []any{}

	if filter.Search != "" {
		query += fmt.Sprintf(` AND (name ILIKE $%d OR description ILIKE $%d)`, len(args)+1, len(args)+1)
		s := "%" + filter.Search + "%"
		args = append(args, s)
	}
	if filter.Category != "" {
		query += fmt.Sprintf(` AND category = $%d`, len(args)+1)
		args = append(args, filter.Category)
	}
	if filter.MinPrice > 0 {
		query += fmt.Sprintf(` AND price >= $%d`, len(args)+1)
		args = append(args, filter.MinPrice)
	}
	if filter.MaxPrice > 0 {
		query += fmt.Sprintf(` AND price <= $%d`, len(args)+1)
		args = append(args, filter.MaxPrice)
	}
	switch filter.Sort {
	case "price_asc":
		query += ` ORDER BY price ASC`
	case "price_desc":
		query += ` ORDER BY price DESC`
	case "newest":
		query += ` ORDER BY created_at DESC`
	default:
		query += ` ORDER BY id DESC`
	}
	query += fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(args)+1, len(args)+2)
	args = append(args, filter.Limit, filter.Offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []model.Product
	for rows.Next() {
		var p model.Product
		var size sql.NullString
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.ImageURL, &p.Category, &size, &p.Stock, &p.CreatedAt); err != nil {
			return nil, err
		}
		p.Size = size.String
		products = append(products, p)
	}
	return products, rows.Err()
}

func (r *ProductRepository) Create(product model.Product) (int64, error) {
	var id int64
	err := r.db.QueryRow(`
		INSERT INTO products(name, description, price, image_url, category, size, stock)
		VALUES($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
		product.Name, product.Description, product.Price, product.ImageURL,
		product.Category, product.Size, product.Stock,
	).Scan(&id)
	return id, err
}

func (r *ProductRepository) GetByID(id int64) (*model.Product, error) {
	product := &model.Product{}
	var size sql.NullString
	err := r.db.QueryRow(`
		SELECT id, name, description, price, image_url, category, size, stock, created_at
		FROM products WHERE id = $1 AND deleted_at IS NULL`, id,
	).Scan(
		&product.ID, &product.Name, &product.Description, &product.Price, &product.ImageURL,
		&product.Category, &size, &product.Stock, &product.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	product.Size = size.String
	return product, nil
}

func (r *ProductRepository) Update(product model.Product) error {
	_, err := r.db.Exec(`
		UPDATE products
		SET name = $1, description = $2, price = $3, image_url = $4,
		    category = $5, size = $6, stock = $7
		WHERE id = $8 AND deleted_at IS NULL`,
		product.Name, product.Description, product.Price, product.ImageURL,
		product.Category, product.Size, product.Stock, product.ID,
	)
	return err
}

func (r *ProductRepository) Delete(id int64) error {
	_, err := r.db.Exec(`UPDATE products SET deleted_at = CURRENT_TIMESTAMP WHERE id = $1 AND deleted_at IS NULL`, id)
	return err
}
