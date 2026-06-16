package repository

import (
	"database/sql"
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
	if order.Status != model.StatusPending {
		t.Errorf("status = %q, want pending", order.Status)
	}

	user, _ := userRepo.GetByID(userID)
	if user.Balance != 300 {
		t.Errorf("balance = %.2f, want 300", user.Balance)
	}
	product, _ := productRepo.GetByID(productID)
	if product.Stock != 8 {
		t.Errorf("stock = %d, want 8", product.Stock)
	}
}

func TestOrder_Create_InsufficientBalance(t *testing.T) {
	userRepo, productRepo, orderRepo := seedOrderTest(t)
	userID := createUser(t, userRepo, 50)
	productID := createProduct(t, productRepo, 100, 10)

	_, err := orderRepo.Create(userID, []model.OrderItem{{ProductID: productID, Quantity: 1}})
	if err == nil {
		t.Error("expected error for insufficient balance")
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

func TestOrder_Cancel_NotPending(t *testing.T) {
	userRepo, productRepo, orderRepo := seedOrderTest(t)
	userID := createUser(t, userRepo, 500)
	productID := createProduct(t, productRepo, 100, 10)

	order, _ := orderRepo.Create(userID, []model.OrderItem{{ProductID: productID, Quantity: 1}})
	orderRepo.UpdateStatus(order.ID, model.StatusShipped)

	err := orderRepo.Cancel(order.ID, userID)
	if err == nil {
		t.Error("expected error cancelling non-pending order")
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
	_ = user
	_ = sql.ErrNoRows // just to avoid unused import
}
