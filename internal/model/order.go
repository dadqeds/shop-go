package model

type OrderStatus string

const (
    StatusPending   OrderStatus = "pending"
    StatusPaid      OrderStatus = "paid"
    StatusShipped   OrderStatus = "shipped"
    StatusCancelled OrderStatus = "cancelled"
)

type Order struct {
    ID          int64       `json:"id"`
    UserID      int64       `json:"user_id"`
    Status      OrderStatus `json:"status"`
    TotalAmount float64     `json:"total_amount"`
    Items       []OrderItem `json:"items,omitempty"`
}

type OrderItem struct {
    ID               int64   `json:"id"`
    OrderID          int64   `json:"order_id"`
    ProductID        int64   `json:"product_id"`
    Quantity         int     `json:"quantity"`
    PriceAtPurchase  float64 `json:"price_at_purchase"`
}