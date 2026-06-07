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

func (r *ProductRepository) GetAll() ([]model.Product, error) {
	rows, err := r.db.Query(`SELECT id, name, description, price, image_url, category, stock FROM products`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []model.Product
	for rows.Next() {
		var p model.Product
		err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.ImageURL, &p.Category, &p.Stock)
		if err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}

func (r *ProductRepository) Create(product model.Product) (int64, error) {
	result, err := r.db.Exec(`
		INSERT INTO products(name, description, price, image_url, category, stock)
		VALUES(?, ?, ?, ?, ?, ?, ?)`,
		product.Name, product.Description, product.Price, product.ImageURL,
		product.Category, product.Stock,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *ProductRepository) GetByID(id int64) (*model.Product, error) {
	product := &model.Product{}
	err := r.db.QueryRow(`
		SELECT id, name, description, price, image_url, category, stock
		FROM products WHERE id = ?`,
		id,
	).Scan(
		&product.ID, &product.Name, &product.Description, &product.Price, &product.ImageURL,
		&product.Category, &product.Stock,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return product, nil
}

func (r *ProductRepository) Update(product model.Product) error {
	_, err := r.db.Exec(`
		UPDATE products
		SET name = ?, description = ?, price = ?, image_url = ?,
		    category = ?, stock = ?
		WHERE id = ?`,
		product.Name, product.Description, product.Price, product.ImageURL,
		product.Category, product.Stock,
		product.ID,
	)
	return err
}

func (r *ProductRepository) Delete(id int64) error {
    _, err := r.db.Exec(`DELETE FROM order_items WHERE product_id = ?`, id)
    if err != nil {
        return err
    }
    _, err = r.db.Exec(`DELETE FROM products WHERE id = ?`, id)
    return err
}