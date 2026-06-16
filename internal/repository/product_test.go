package repository

import (
	"shop/internal/model"
	"testing"
)

func TestProduct_Create(t *testing.T) {
	repo := NewProductRepository(newTestDB(t))
	id, err := repo.Create(model.Product{Name: "Test", Price: 99.99, Stock: 10})
	if err != nil || id == 0 {
		t.Fatalf("Create: err=%v id=%d", err, id)
	}
}

func TestProduct_GetAll_NoFilter(t *testing.T) {
	repo := NewProductRepository(newTestDB(t))
	repo.Create(model.Product{Name: "A", Price: 10, Stock: 5})
	repo.Create(model.Product{Name: "B", Price: 20, Stock: 3})

	products, err := repo.GetAll(model.ProductFilter{Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	if len(products) != 2 {
		t.Errorf("got %d products, want 2", len(products))
	}
}

func TestProduct_FilterByCategory(t *testing.T) {
	repo := NewProductRepository(newTestDB(t))
	repo.Create(model.Product{Name: "A", Price: 10, Category: "shoes", Stock: 5})
	repo.Create(model.Product{Name: "B", Price: 20, Category: "shirts", Stock: 3})

	products, err := repo.GetAll(model.ProductFilter{Category: "shoes", Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	if len(products) != 1 || products[0].Name != "A" {
		t.Errorf("got %v", products)
	}
}

func TestProduct_FilterByPrice(t *testing.T) {
	repo := NewProductRepository(newTestDB(t))
	repo.Create(model.Product{Name: "Cheap", Price: 10, Stock: 1})
	repo.Create(model.Product{Name: "Mid", Price: 50, Stock: 1})
	repo.Create(model.Product{Name: "Expensive", Price: 100, Stock: 1})

	products, err := repo.GetAll(model.ProductFilter{MinPrice: 20, MaxPrice: 80, Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	if len(products) != 1 || products[0].Name != "Mid" {
		t.Errorf("price filter failed: got %v", products)
	}
}

func TestProduct_Search(t *testing.T) {
	repo := NewProductRepository(newTestDB(t))
	repo.Create(model.Product{Name: "Nike Air", Price: 100, Stock: 1})
	repo.Create(model.Product{Name: "Adidas Run", Price: 90, Stock: 1})

	products, err := repo.GetAll(model.ProductFilter{Search: "nike", Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	if len(products) != 1 || products[0].Name != "Nike Air" {
		t.Errorf("search failed: got %v", products)
	}
}

func TestProduct_Delete(t *testing.T) {
	repo := NewProductRepository(newTestDB(t))
	id, _ := repo.Create(model.Product{Name: "ToDelete", Price: 10, Stock: 5})

	if err := repo.Delete(id); err != nil {
		t.Fatal(err)
	}
	p, err := repo.GetByID(id)
	if err != nil || p != nil {
		t.Errorf("expected nil after delete, got %v", p)
	}
}

func TestProduct_Update(t *testing.T) {
	repo := NewProductRepository(newTestDB(t))
	id, _ := repo.Create(model.Product{Name: "Old", Price: 10, Stock: 5})

	err := repo.Update(model.Product{ID: id, Name: "New", Price: 20, Stock: 3})
	if err != nil {
		t.Fatal(err)
	}
	p, _ := repo.GetByID(id)
	if p.Name != "New" || p.Price != 20 {
		t.Errorf("update failed: got %v", p)
	}
}
