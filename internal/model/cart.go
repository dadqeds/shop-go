package model

import "time"

type CartItem struct {
	ID           int64     `json:"id"`
	UserID       int64     `json:"user_id"`
	ProductID    int64     `json:"product_id"`
	Quantity     int       `json:"quantity"`
	Size         string    `json:"size,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	ProductName  string    `json:"product_name"`
	ProductPrice float64   `json:"product_price"`
	ProductImage string    `json:"product_image,omitempty"`
	ProductStock int       `json:"product_stock"`
}
