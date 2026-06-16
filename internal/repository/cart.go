package repository

import (
	"database/sql"
	"shop/internal/model"
)

type CartRepository struct {
	db *sql.DB
}

func NewCartRepository(db *sql.DB) *CartRepository {
	return &CartRepository{db: db}
}

func (r *CartRepository) GetByUserID(userID int64) ([]model.CartItem, error) {
	rows, err := r.db.Query(`
		SELECT ci.id, ci.user_id, ci.product_id, ci.quantity, ci.size, ci.created_at,
		       p.name, p.price, COALESCE(p.image_url, ''), p.stock
		FROM cart_items ci
		JOIN products p ON p.id = ci.product_id
		WHERE ci.user_id = ?
		ORDER BY ci.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []model.CartItem
	for rows.Next() {
		var item model.CartItem
		if err := rows.Scan(
			&item.ID, &item.UserID, &item.ProductID, &item.Quantity, &item.Size, &item.CreatedAt,
			&item.ProductName, &item.ProductPrice, &item.ProductImage, &item.ProductStock,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *CartRepository) Upsert(userID, productID int64, quantity int, size string) error {
	_, err := r.db.Exec(`
		INSERT INTO cart_items(user_id, product_id, quantity, size)
		VALUES(?, ?, ?, ?)
		ON CONFLICT(user_id, product_id, size) DO UPDATE SET quantity = quantity + excluded.quantity
	`, userID, productID, quantity, size)
	return err
}

func (r *CartRepository) UpdateQuantity(id, userID int64, quantity int) error {
	_, err := r.db.Exec(
		`UPDATE cart_items SET quantity = ? WHERE id = ? AND user_id = ?`,
		quantity, id, userID,
	)
	return err
}

func (r *CartRepository) Delete(id, userID int64) error {
	_, err := r.db.Exec(`DELETE FROM cart_items WHERE id = ? AND user_id = ?`, id, userID)
	return err
}

func (r *CartRepository) Clear(userID int64) error {
	_, err := r.db.Exec(`DELETE FROM cart_items WHERE user_id = ?`, userID)
	return err
}
