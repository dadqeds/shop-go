package repository

import (
	"errors"
	"fmt"
	"shop/internal/model"
	"testing"
)

func seedOrderTest(t *testing.T) (*UserRepository, *ProductRepository, *OrderRepository) {
	t.Helper()
	db := newTestDB(t)
	return NewUserRepository(db), NewProductRepository(db), NewOrderRepository(db)
}

func createUser(t *testing.T, repo *UserRepository, balance float64) int64 {
	t.Helper()
	id, err := repo.Create(model.User{
		Email: "u@test.com", PasswordHash: "h", Name: "User",
		Role: model.RoleClient, Balance: balance,
	})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func createProduct(t *testing.T, repo *ProductRepository, price float64, stock int) int64 {
	t.Helper()
	id, err := repo.Create(model.Product{Name: "P", Price: price, Stock: stock})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestOrder_Create(t *testing.T) {
	userRepo, productRepo, orderRepo := seedOrderTest(t)
	userID := createUser(t, userRepo, 500)
	productID := createProduct(t, productRepo, 100, 10)

	order, err := orderRepo.Create(userID, []model.OrderItem{{ProductID: productID, Quantity: 2}})
	if err != nil {
		t.Fatal(err)
	}
	if order.TotalAmount != 200 {
		t.Errorf("total = %.2f, want 200", order.TotalAmount)
	}
	if order.Status != model.StatusPaid {
		t.Errorf("status = %q, want paid", order.Status)
	}

	user, _ := userRepo.GetByID(userID)
	if user.Balance != 500 {
		t.Errorf("balance = %.2f, want 500", user.Balance)
	}
	product, _ := productRepo.GetByID(productID)
	if product.Stock != 8 {
		t.Errorf("stock = %d, want 8", product.Stock)
	}
}

func TestOrder_Create_DemoWithZeroBalance(t *testing.T) {
	userRepo, productRepo, orderRepo := seedOrderTest(t)
	userID := createUser(t, userRepo, 0)
	productID := createProduct(t, productRepo, 100, 10)

	order, err := orderRepo.Create(userID, []model.OrderItem{{ProductID: productID, Quantity: 1}})
	if err != nil {
		t.Fatal(err)
	}
	if order.PaymentMethod != "demo" {
		t.Fatalf("method %q", order.PaymentMethod)
	}
}

func TestOrder_Create_InsufficientStock(t *testing.T) {
	userRepo, productRepo, orderRepo := seedOrderTest(t)
	userID := createUser(t, userRepo, 1000)
	productID := createProduct(t, productRepo, 10, 2)

	_, err := orderRepo.Create(userID, []model.OrderItem{{ProductID: productID, Quantity: 5}})
	if err == nil {
		t.Error("expected error for insufficient stock")
	}
}

func TestOrder_GetByID_WithItems(t *testing.T) {
	userRepo, productRepo, orderRepo := seedOrderTest(t)
	userID := createUser(t, userRepo, 500)
	productID := createProduct(t, productRepo, 50, 10)

	created, _ := orderRepo.Create(userID, []model.OrderItem{{ProductID: productID, Quantity: 1}})

	order, err := orderRepo.GetByID(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if order == nil {
		t.Fatal("expected order, got nil")
	}
	if len(order.Items) == 0 {
		t.Error("expected items in order")
	}
}

func TestOrder_Cancel(t *testing.T) {
	userRepo, productRepo, orderRepo := seedOrderTest(t)
	userID := createUser(t, userRepo, 500)
	productID := createProduct(t, productRepo, 100, 10)

	order, _ := orderRepo.Create(userID, []model.OrderItem{{ProductID: productID, Quantity: 3}})

	if err := orderRepo.Cancel(order.ID, userID); err != nil {
		t.Fatal(err)
	}

	user, _ := userRepo.GetByID(userID)
	if user.Balance != 500 {
		t.Errorf("balance after cancel = %.2f, want 500", user.Balance)
	}
	product, _ := productRepo.GetByID(productID)
	if product.Stock != 10 {
		t.Errorf("stock after cancel = %d, want 10", product.Stock)
	}
	updated, _ := orderRepo.GetByID(order.ID)
	if updated.Status != model.StatusCancelled {
		t.Errorf("status = %q, want cancelled", updated.Status)
	}
}

func TestOrder_Cancel_WrongUser(t *testing.T) {
	userRepo, productRepo, orderRepo := seedOrderTest(t)
	userID := createUser(t, userRepo, 500)
	productID := createProduct(t, productRepo, 100, 10)

	order, _ := orderRepo.Create(userID, []model.OrderItem{{ProductID: productID, Quantity: 1}})

	err := orderRepo.Cancel(order.ID, 999)
	if err == nil {
		t.Error("expected error cancelling another user's order")
	}
}

func TestOrder_Cancel_Shipped(t *testing.T) {
	userRepo, productRepo, orderRepo := seedOrderTest(t)
	userID := createUser(t, userRepo, 500)
	productID := createProduct(t, productRepo, 100, 10)

	order, _ := orderRepo.Create(userID, []model.OrderItem{{ProductID: productID, Quantity: 1}})
	orderRepo.UpdateStatus(order.ID, model.StatusShipped)

	err := orderRepo.Cancel(order.ID, userID)
	if err == nil {
		t.Error("expected error cancelling shipped order")
	}
}

func TestOrder_GetByUserID(t *testing.T) {
	userRepo, productRepo, orderRepo := seedOrderTest(t)
	userID := createUser(t, userRepo, 1000)
	productID := createProduct(t, productRepo, 50, 20)

	orderRepo.Create(userID, []model.OrderItem{{ProductID: productID, Quantity: 1}})
	orderRepo.Create(userID, []model.OrderItem{{ProductID: productID, Quantity: 2}})

	orders, err := orderRepo.GetByUserID(userID, "", 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(orders) != 2 {
		t.Errorf("got %d orders, want 2", len(orders))
	}
	for _, o := range orders {
		if len(o.Items) == 0 {
			t.Error("order missing items")
		}
	}
}

// убеждаемся что Rollback при ошибке не оставляет мусора
func TestOrder_Create_RollbackOnError(t *testing.T) {
	userRepo, productRepo, orderRepo := seedOrderTest(t)
	userID := createUser(t, userRepo, 1000)
	productID := createProduct(t, productRepo, 10, 5)

	// first order - ok
	orderRepo.Create(userID, []model.OrderItem{{ProductID: productID, Quantity: 2}})

	// second order - stock not enough
	_, err := orderRepo.Create(userID, []model.OrderItem{{ProductID: productID, Quantity: 10}})
	if err == nil {
		t.Fatal("expected error")
	}

	// stock and balance should be unchanged after failed order
	product, _ := productRepo.GetByID(productID)
	if product.Stock != 3 {
		t.Errorf("stock = %d after failed order, want 3", product.Stock)
	}

	user, _ := userRepo.GetByID(userID)
	if user.Balance != 1000 {
		t.Errorf("balance changed: %v", user.Balance)
	}
}

func TestCheckout_ConcurrentLastItem(t *testing.T) {
	for _, sameCart := range []bool{false, true} {
		t.Run(fmt.Sprintf("same cart=%t", sameCart), func(t *testing.T) {
			database := newTestDB(t)
			users, products, orders, carts := NewUserRepository(database), NewProductRepository(database), NewOrderRepository(database), NewCartRepository(database)
			buyer := createUser(t, users, 0)
			other := buyer
			if !sameCart {
				var err error
				other, err = users.Create(model.User{Email: "other@test.com", Name: "Other", Role: model.RoleClient})
				if err != nil {
					t.Fatal(err)
				}
			}
			productID := createProduct(t, products, 30, 1)
			if err := carts.Upsert(buyer, productID, 1, ""); err != nil {
				t.Fatal(err)
			}
			if !sameCart {
				if err := carts.Upsert(other, productID, 1, ""); err != nil {
					t.Fatal(err)
				}
			}
			start := make(chan struct{})
			results := make(chan error, 2)
			for _, userID := range []int64{buyer, other} {
				go func() { <-start; _, err := orders.Checkout(userID); results <- err }()
			}
			close(start)
			successes := 0
			for range 2 {
				err := <-results
				if err == nil {
					successes++
					continue
				}
				var business OrderError
				if !errors.As(err, &business) {
					t.Fatal(err)
				}
			}
			if successes != 1 {
				t.Fatalf("successful checkouts %d, want 1", successes)
			}
			product, err := products.GetByID(productID)
			if err != nil || product.Stock != 0 {
				t.Fatalf("stock after checkout: %+v, %v", product, err)
			}
			var cartCount int
			if err := database.QueryRow(`SELECT COUNT(*) FROM cart_items`).Scan(&cartCount); err != nil {
				t.Fatal(err)
			}
			wantCartCount := 0
			if !sameCart {
				wantCartCount = 1
			}
			if cartCount != wantCartCount {
				t.Fatalf("remaining carts %d, want %d", cartCount, wantCartCount)
			}
		})
	}
}

func TestOrder_CannotReopenShippedOrder(t *testing.T) {
	users, products, orders := seedOrderTest(t)
	userID := createUser(t, users, 0)
	productID := createProduct(t, products, 10, 2)
	order, err := orders.Create(userID, []model.OrderItem{{ProductID: productID, Quantity: 1}})
	if err != nil || order.Status != model.StatusPaid {
		t.Fatalf("expected a paid order: %+v, %v", order, err)
	}
	if err := orders.UpdateStatus(order.ID, model.StatusShipped); err != nil {
		t.Fatal(err)
	}
	if err := orders.UpdateStatus(order.ID, model.StatusPaid); err == nil {
		t.Fatal("shipped order reopened")
	}
	if _, err := orders.CancelAndGetProducts(order.ID, 0); err == nil {
		t.Fatal("admin cancelled a shipped order")
	}
	updated, err := orders.GetByID(order.ID)
	if err != nil || updated.Status != model.StatusShipped {
		t.Fatalf("expected a shipped order: %+v, %v", updated, err)
	}
}
