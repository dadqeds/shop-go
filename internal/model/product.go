package model

type Product struct {
    ID          int64   `json:"id"`
    Name        string  `json:"name"`
    Description string  `json:"description"`
    Price       float64 `json:"price"`
    ImageURL    string  `json:"image_url"`
    Category    string  `json:"category"`
    Size        string  `json:"size"`
    Stock       int     `json:"stock"`
}