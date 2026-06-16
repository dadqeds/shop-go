package repository

import (
	"database/sql"
	"fmt"
	"shop/internal/model"
	"time"
)

type OrderRepository struct {
	db *sql.DB
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) loadItems(orderID int64) ([]model.OrderItem, error) {
	rows, err := r.db.Query(
		`SELECT id, order_id, product_id, quantity, price_at_purchase
		 FROM order_items WHERE order_id = ?`, orderID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []model.OrderItem
	for rows.Next() {
		var item model.OrderItem
		if err := rows.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.Quantity, &item.PriceAtPurchase); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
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
	if err = tx.QueryRow(`SELECT balance FROM users WHERE id = ?`, userID).Scan(&balance); err != nil {
		return nil, err
	}
	if balance < totalAmount {
		return nil, fmt.Errorf("недостаточно средств: нужно %.2f, есть %.2f", totalAmount, balance)
	}

	if _, err = tx.Exec(`UPDATE users SET balance = balance - ? WHERE id = ?`, totalAmount, userID); err != nil {
		return nil, err
	}
	for _, item := range items {
		if _, err = tx.Exec(`UPDATE products SET stock = stock - ? WHERE id = ?`, item.Quantity, item.ProductID); err != nil {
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
		if _, err = tx.Exec(
			`INSERT INTO order_items(order_id, product_id, quantity, price_at_purchase) VALUES(?, ?, ?, ?)`,
			orderID, item.ProductID, item.Quantity, item.PriceAtPurchase,
		); err != nil {
			return nil, err
		}
		items[i].OrderID = orderID
	}

	order := &model.Order{
		ID:          orderID,
		UserID:      userID,
		Status:      model.StatusPending,
		TotalAmount: totalAmount,
		CreatedAt:   time.Now().UTC(),
		Items:       items,
	}
	return order, tx.Commit()
}

func (r *OrderRepository) GetByID(id int64) (*model.Order, error) {
	order := &model.Order{}
	err := r.db.QueryRow(
		`SELECT id, user_id, status, total_amount, created_at FROM orders WHERE id = ?`, id,
	).Scan(&order.ID, &order.UserID, &order.Status, &order.TotalAmount, &order.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	items, err := r.loadItems(id)
	if err != nil {
		return nil, err
	}
	order.Items = items
	return order, nil
}

func (r *OrderRepository) GetByUserID(userID int64, status model.OrderStatus, limit, offset int) ([]model.Order, error) {
	query := `SELECT id, user_id, status, total_amount, created_at FROM orders WHERE user_id = ?`
	args := []any{userID}
	if status != "" {
		query += ` AND status = ?`
		args = append(args, status)
	}
	query += ` ORDER BY created_at DESC LIMIT ? OFFSET ?`
	args = append(args, limit, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	var orders []model.Order
	for rows.Next() {
		var o model.Order
		if err := rows.Scan(&o.ID, &o.UserID, &o.Status, &o.TotalAmount, &o.CreatedAt); err != nil {
			rows.Close()
			return nil, err
		}
		orders = append(orders, o)
	}
	rows.Close()

	for i := range orders {
		items, err := r.loadItems(orders[i].ID)
		if err != nil {
			return nil, err
		}
		orders[i].Items = items
	}
	return orders, nil
}

func (r *OrderRepository) GetAll(limit, offset int) ([]model.Order, error) {
	rows, err := r.db.Query(
		`SELECT id, user_id, status, total_amount, created_at FROM orders ORDER BY created_at DESC LIMIT ? OFFSET ?`,
		limit, offset,
	)
	if err != nil {
		return nil, err
	}
	var orders []model.Order
	for rows.Next() {
		var o model.Order
		if err := rows.Scan(&o.ID, &o.UserID, &o.Status, &o.TotalAmount, &o.CreatedAt); err != nil {
			rows.Close()
			return nil, err
		}
		orders = append(orders, o)
	}
	rows.Close()

	for i := range orders {
		items, err := r.loadItems(orders[i].ID)
		if err != nil {
			return nil, err
		}
		orders[i].Items = items
	}
	return orders, nil
}

func (r *OrderRepository) UpdateStatus(id int64, status model.OrderStatus) error {
	_, err := r.db.Exec(`UPDATE orders SET status = ? WHERE id = ?`, status, id)
	return err
}

func (r *OrderRepository) Cancel(id, userID int64) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var ownerID int64
	var status model.OrderStatus
	var totalAmount float64
	err = tx.QueryRow(
		`SELECT user_id, status, total_amount FROM orders WHERE id = ?`, id,
	).Scan(&ownerID, &status, &totalAmount)
	if err == sql.ErrNoRows {
		return fmt.Errorf("заказ не найден")
	}
	if err != nil {
		return err
	}
	if ownerID != userID {
		return fmt.Errorf("нет доступа")
	}
	if status != model.StatusPending {
		return fmt.Errorf("отменить можно только заказ в статусе pending")
	}

	rows, err := tx.Query(`SELECT product_id, quantity FROM order_items WHERE order_id = ?`, id)
	if err != nil {
		return err
	}
	type itemRow struct {
		ProductID int64
		Qty       int
	}
	var itemRows []itemRow
	for rows.Next() {
		var ir itemRow
		if err := rows.Scan(&ir.ProductID, &ir.Qty); err != nil {
			rows.Close()
			return err
		}
		itemRows = append(itemRows, ir)
	}
	rows.Close()

	for _, ir := range itemRows {
		if _, err = tx.Exec(`UPDATE products SET stock = stock + ? WHERE id = ?`, ir.Qty, ir.ProductID); err != nil {
			return err
		}
	}
	if _, err = tx.Exec(`UPDATE users SET balance = balance + ? WHERE id = ?`, totalAmount, userID); err != nil {
		return err
	}
	if _, err = tx.Exec(`UPDATE orders SET status = ? WHERE id = ?`, model.StatusCancelled, id); err != nil {
		return err
	}
	return tx.Commit()
}
