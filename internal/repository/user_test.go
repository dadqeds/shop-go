package repository

import (
	"shop/internal/model"
	"testing"
)

func TestUser_CreateAndGet(t *testing.T) {
	repo := NewUserRepository(newTestDB(t))

	id, err := repo.Create(model.User{
		Email: "test@example.com", PasswordHash: "hash",
		Name: "Test User", Role: model.RoleClient,
	})
	if err != nil {
		t.Fatal(err)
	}
	if id == 0 {
		t.Fatal("expected non-zero id")
	}

	user, err := repo.GetByID(id)
	if err != nil {
		t.Fatal(err)
	}
	if user == nil || user.Email != "test@example.com" {
		t.Fatalf("GetByID: got %v", user)
	}
}

func TestUser_GetByEmail(t *testing.T) {
	repo := NewUserRepository(newTestDB(t))
	repo.Create(model.User{Email: "a@b.com", PasswordHash: "h", Name: "A", Role: model.RoleClient})

	found, err := repo.GetByEmail("a@b.com")
	if err != nil || found == nil {
		t.Fatalf("expected user, got err=%v user=%v", err, found)
	}

	notFound, err := repo.GetByEmail("nobody@b.com")
	if err != nil || notFound != nil {
		t.Fatalf("expected nil for unknown email, got %v", notFound)
	}
}

func TestUser_AddBalance(t *testing.T) {
	repo := NewUserRepository(newTestDB(t))
	id, _ := repo.Create(model.User{
		Email: "x@x.com", PasswordHash: "h", Name: "X",
		Role: model.RoleClient, Balance: 100,
	})

	if err := repo.AddBalance(id, 50); err != nil {
		t.Fatal(err)
	}
	user, _ := repo.GetByID(id)
	if user.Balance != 150 {
		t.Errorf("balance = %.2f, want 150.00", user.Balance)
	}
}

func TestUser_UpdateProfile(t *testing.T) {
	repo := NewUserRepository(newTestDB(t))
	id, _ := repo.Create(model.User{Email: "p@p.com", PasswordHash: "old", Name: "Old", Role: model.RoleClient})

	if err := repo.UpdateProfile(id, "New Name", "newhash"); err != nil {
		t.Fatal(err)
	}
	user, _ := repo.GetByID(id)
	if user.Name != "New Name" || user.PasswordHash != "newhash" {
		t.Errorf("got name=%q hash=%q", user.Name, user.PasswordHash)
	}
}

func TestUser_GetAll(t *testing.T) {
	repo := NewUserRepository(newTestDB(t))
	repo.Create(model.User{Email: "a@a.com", PasswordHash: "h", Name: "A", Role: model.RoleClient})
	repo.Create(model.User{Email: "b@b.com", PasswordHash: "h", Name: "B", Role: model.RoleClient})

	users, err := repo.GetAll(20, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(users) != 2 {
		t.Errorf("got %d users, want 2", len(users))
	}
}
