package repository

import (
	"database/sql"
	"fmt"
	"maps"
	"math"
	"shop/internal/model"
	"slices"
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
		 FROM order_items WHERE order_id = $1`, orderID,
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
	return items, rows.Err()
}

// OrderError is a business-rule failure that can be shown to the customer.
type OrderError string

func (e OrderError) Error() string { return string(e) }

func (r *OrderRepository) Create(userID int64, items []model.OrderItem) (*model.Order, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	order, err := createOrder(tx, userID, items)
	if err != nil {
		return nil, err
	}
	return order, tx.Commit()
}

func (r *OrderRepository) Checkout(userID int64) (*model.Order, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	// Deleting and returning the selected rows claims the cart for this transaction.
	// A concurrent checkout waits and then sees no rows if this one commits.
	rows, err := tx.Query(`DELETE FROM cart_items c USING products p WHERE c.user_id = $1 AND c.product_id = p.id AND p.deleted_at IS NULL RETURNING c.product_id, c.quantity`, userID)
	if err != nil {
		return nil, err
	}
	var items []model.OrderItem
	for rows.Next() {
		var item model.OrderItem
		if err := rows.Scan(&item.ProductID, &item.Quantity); err != nil {
			rows.Close()
			return nil, err
		}
		items = append(items, item)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	order, err := createOrder(tx, userID, items)
	if err != nil {
		return nil, err
	}
	return order, tx.Commit()
}

func createOrder(tx *sql.Tx, userID int64, items []model.OrderItem) (*model.Order, error) {
	if len(items) == 0 {
		return nil, OrderError("корзина или заказ пусты")
	}
	quantities := make(map[int64]int64, len(items))
	for _, item := range items {
		if item.ProductID <= 0 || item.Quantity <= 0 || item.Quantity > math.MaxInt32 {
			return nil, OrderError("недопустимый товар или количество")
		}
		quantities[item.ProductID] += int64(item.Quantity)
		if quantities[item.ProductID] > math.MaxInt32 {
			return nil, OrderError("недопустимое количество")
		}
	}
	prices := make(map[int64]float64, len(quantities))
	// Lock all product rows in a consistent order, including for multi-item orders.
	for _, id := range slices.Sorted(maps.Keys(quantities)) {
		var price float64
		err := tx.QueryRow(`UPDATE products SET stock = stock - $1 WHERE id = $2 AND stock >= $1 AND deleted_at IS NULL RETURNING price`, quantities[id], id).Scan(&price)
		if err == sql.ErrNoRows {
			return nil, OrderError(fmt.Sprintf("товар %d недоступен в нужном количестве", id))
		}
		if err != nil {
			return nil, err
		}
		prices[id] = price
	}
	var totalCents int64
	for i := range items {
		items[i].PriceAtPurchase = prices[items[i].ProductID]
		priceCents := int64(math.Round(items[i].PriceAtPurchase * 100))
		if priceCents > (math.MaxInt64-totalCents)/int64(items[i].Quantity) {
			return nil, OrderError("сумма заказа слишком велика")
		}
		totalCents += priceCents * int64(items[i].Quantity)
	}
	order := &model.Order{UserID: userID, Status: model.StatusPaid, TotalAmount: float64(totalCents) / 100, PaymentMethod: "demo", Items: items}
	err := tx.QueryRow(`INSERT INTO orders(user_id,status,total_amount,payment_method) VALUES($1,$2,$3,$4) RETURNING id,created_at`, userID, order.Status, order.TotalAmount, order.PaymentMethod).Scan(&order.ID, &order.CreatedAt)
	if err != nil {
		return nil, err
	}
	for i := range order.Items {
		item := &order.Items[i]
		item.OrderID = order.ID
		err := tx.QueryRow(`INSERT INTO order_items(order_id,product_id,quantity,price_at_purchase) VALUES($1,$2,$3,$4) RETURNING id`, order.ID, item.ProductID, item.Quantity, item.PriceAtPurchase).Scan(&item.ID)
		if err != nil {
			return nil, err
		}
	}
	return order, nil
}

func (r *OrderRepository) GetByID(id int64) (*model.Order, error) {
	order := &model.Order{}
	err := r.db.QueryRow(
		`SELECT id, user_id, status, total_amount, created_at, payment_method FROM orders WHERE id = $1`, id,
	).Scan(&order.ID, &order.UserID, &order.Status, &order.TotalAmount, &order.CreatedAt, &order.PaymentMethod)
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
	query := `SELECT id, user_id, status, total_amount, created_at, payment_method FROM orders WHERE user_id = $1`
	args := []any{userID}
	if status != "" {
		query += ` AND status = $2`
		args = append(args, status)
	}
	query += fmt.Sprintf(` ORDER BY created_at DESC LIMIT $%d OFFSET $%d`, len(args)+1, len(args)+2)
	args = append(args, limit, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	var orders []model.Order
	for rows.Next() {
		var o model.Order
		if err := rows.Scan(&o.ID, &o.UserID, &o.Status, &o.TotalAmount, &o.CreatedAt, &o.PaymentMethod); err != nil {
			rows.Close()
			return nil, err
		}
		orders = append(orders, o)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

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
		`SELECT id, user_id, status, total_amount, created_at, payment_method FROM orders ORDER BY created_at DESC LIMIT $1 OFFSET $2`,
		limit, offset,
	)
	if err != nil {
		return nil, err
	}
	var orders []model.Order
	for rows.Next() {
		var o model.Order
		if err := rows.Scan(&o.ID, &o.UserID, &o.Status, &o.TotalAmount, &o.CreatedAt, &o.PaymentMethod); err != nil {
			rows.Close()
			return nil, err
		}
		orders = append(orders, o)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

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
	if status != model.StatusShipped {
		return OrderError("заказ можно только отметить отправленным")
	}
	result, err := r.db.Exec(`UPDATE orders SET status = $1 WHERE id = $2 AND status IN ('paid', 'shipped')`, status, id)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return OrderError("заказ не найден или недоступен для отправки")
	}
	return nil
}

func (r *OrderRepository) Cancel(id, userID int64) error {
	_, err := r.CancelAndGetProducts(id, userID)
	return err
}

// A zero userID is used only by the admin status action.
func (r *OrderRepository) CancelAndGetProducts(id, userID int64) ([]int64, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var owner int64
	var status model.OrderStatus
	err = tx.QueryRow(`SELECT user_id,status FROM orders WHERE id = $1 FOR UPDATE`, id).Scan(&owner, &status)
	if err == sql.ErrNoRows {
		return nil, OrderError("заказ не найден")
	}
	if err != nil {
		return nil, err
	}
	if userID != 0 && userID != owner {
		return nil, OrderError("нет доступа")
	}
	if status == model.StatusCancelled && userID == 0 {
		return nil, nil
	}
	if status != model.StatusPaid {
		return nil, OrderError("заказ нельзя отменить в текущем статусе")
	}
	rows, err := tx.Query(`SELECT product_id,SUM(quantity) FROM order_items WHERE order_id = $1 GROUP BY product_id ORDER BY product_id`, id)
	if err != nil {
		return nil, err
	}
	quantities := map[int64]int64{}
	for rows.Next() {
		var productID, qty int64
		if err := rows.Scan(&productID, &qty); err != nil {
			rows.Close()
			return nil, err
		}
		quantities[productID] = qty
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	ids := slices.Sorted(maps.Keys(quantities))
	for _, id := range ids {
		if _, err := tx.Exec(`UPDATE products SET stock = stock + $1 WHERE id = $2`, quantities[id], id); err != nil {
			return nil, err
		}
	}
	if _, err := tx.Exec(`UPDATE orders SET status = $1 WHERE id = $2`, model.StatusCancelled, id); err != nil {
		return nil, err
	}
	return ids, tx.Commit()
}
