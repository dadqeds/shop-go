package repository

import (
	"database/sql"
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
	          FROM products WHERE 1=1`
	args := []any{}

	if filter.Search != "" {
		query += ` AND (name LIKE ? OR description LIKE ?)`
		s := "%" + filter.Search + "%"
		args = append(args, s, s)
	}
	if filter.Category != "" {
		query += ` AND category = ?`
		args = append(args, filter.Category)
	}
	if filter.MinPrice > 0 {
		query += ` AND price >= ?`
		args = append(args, filter.MinPrice)
	}
	if filter.MaxPrice > 0 {
		query += ` AND price <= ?`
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
	query += ` LIMIT ? OFFSET ?`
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
	return products, nil
}

func (r *ProductRepository) Create(product model.Product) (int64, error) {
	result, err := r.db.Exec(`
		INSERT INTO products(name, description, price, image_url, category, size, stock)
		VALUES(?, ?, ?, ?, ?, ?, ?)`,
		product.Name, product.Description, product.Price, product.ImageURL,
		product.Category, product.Size, product.Stock,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *ProductRepository) GetByID(id int64) (*model.Product, error) {
	product := &model.Product{}
	var size sql.NullString
	err := r.db.QueryRow(`
		SELECT id, name, description, price, image_url, category, size, stock, created_at
		FROM products WHERE id = ?`, id,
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
		SET name = ?, description = ?, price = ?, image_url = ?,
		    category = ?, size = ?, stock = ?
		WHERE id = ?`,
		product.Name, product.Description, product.Price, product.ImageURL,
		product.Category, product.Size, product.Stock, product.ID,
	)
	return err
}

func (r *ProductRepository) Delete(id int64) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec(`DELETE FROM order_items WHERE product_id = ?`, id); err != nil {
		return err
	}
	if _, err = tx.Exec(`DELETE FROM products WHERE id = ?`, id); err != nil {
		return err
	}
	return tx.Commit()
}

