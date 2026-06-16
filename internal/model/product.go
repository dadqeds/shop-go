package model

import "time"

type Product struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       float64   `json:"price"`
	ImageURL    string    `json:"image_url"`
	Category    string    `json:"category"`
	Size        string    `json:"size,omitempty"`
	Stock       int       `json:"stock"`
	CreatedAt   time.Time `json:"created_at"`
}

type ProductFilter struct {
	Search   string
	Category string
	MinPrice float64
	MaxPrice float64
	Sort     string
	Limit    int
	Offset   int
}
