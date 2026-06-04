package repository

import (
	"database/sql"
	"fmt"
	"shop/internal/model"
)

type OrderRepository struct {
	db *sql.DB
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) Create(userID int64, items []model.OrderItem) (*model.Order, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var totalAmount float64
	for i, item := range items {
		var price float64
		var stock int
		err := tx.QueryRow(
			`SELECT price, stock FROM products WHERE id = ?`, item.ProductID,
		).Scan(&price, &stock)
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("товар %d не найден", item.ProductID)
		}
		if err != nil {
			return nil, err
		}
		if stock < item.Quantity {
			return nil, fmt.Errorf("товара %d не хватает на складе", item.ProductID)
		}
		totalAmount += price * float64(item.Quantity)
		items[i].PriceAtPurchase = price
	}

	var balance float64
	err = tx.QueryRow(
		`SELECT balance FROM users WHERE id = ?`, userID,
	).Scan(&balance)
	if err != nil {
		return nil, err
	}
	if balance < totalAmount {
		return nil, fmt.Errorf("недостаточно средств: нужно %.2f, есть %.2f", totalAmount, balance)
	}

	_, err = tx.Exec(
		`UPDATE users SET balance = balance - ? WHERE id = ?`, totalAmount, userID,
	)
	if err != nil {
		return nil, err
	}

	for _, item := range items {
		_, err = tx.Exec(
			`UPDATE products SET stock = stock - ? WHERE id = ?`, item.Quantity, item.ProductID,
		)
		if err != nil {
			return nil, err
		}
	}

	result, err := tx.Exec(
		`INSERT INTO orders(user_id, status, total_amount) VALUES(?, ?, ?)`,
		userID, model.StatusPending, totalAmount,
	)
	if err != nil {
		return nil, err
	}
	orderID, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	for i, item := range items {
		_, err = tx.Exec(
			`INSERT INTO order_items(order_id, product_id, quantity, price_at_purchase)
			 VALUES(?, ?, ?, ?)`,
			orderID, item.ProductID, item.Quantity, item.PriceAtPurchase,
		)
		if err != nil {
			return nil, err
		}
		items[i].OrderID = orderID
	}

	order := &model.Order{
		ID:          orderID,
		UserID:      userID,
		Status:      model.StatusPending,
		TotalAmount: totalAmount,
		Items:       items,
	}
	return order, tx.Commit()
}

func (r *OrderRepository) GetByID(id int64) (*model.Order, error) {
	order := &model.Order{}
	err := r.db.QueryRow(
		`SELECT id, user_id, status, total_amount FROM orders WHERE id = ?`, id,
	).Scan(&order.ID, &order.UserID, &order.Status, &order.TotalAmount)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(
		`SELECT id, order_id, product_id, quantity, price_at_purchase
		 FROM order_items WHERE order_id = ?`, id,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var item model.OrderItem
		err := rows.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.Quantity, &item.PriceAtPurchase)
		if err != nil {
			return nil, err
		}
		order.Items = append(order.Items, item)
	}
	return order, nil
}

func (r *OrderRepository) GetByUserID(userID int64) ([]model.Order, error) {
	rows, err := r.db.Query(
		`SELECT id, user_id, status, total_amount FROM orders WHERE user_id = ?`, userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []model.Order
	for rows.Next() {
		var o model.Order
		err := rows.Scan(&o.ID, &o.UserID, &o.Status, &o.TotalAmount)
		if err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}
	return orders, nil
}

func (r *OrderRepository) GetAll() ([]model.Order, error) {
	rows, err := r.db.Query(
		`SELECT id, user_id, status, total_amount FROM orders`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []model.Order
	for rows.Next() {
		var o model.Order
		err := rows.Scan(&o.ID, &o.UserID, &o.Status, &o.TotalAmount)
		if err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}
	return orders, nil
}

func (r *OrderRepository) UpdateStatus(id int64, status model.OrderStatus) error {
	_, err := r.db.Exec(
		`UPDATE orders SET status = ? WHERE id = ?`, status, id,
	)
	return err
}