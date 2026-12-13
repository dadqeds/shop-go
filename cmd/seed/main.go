package main

import (
	"fmt"
	"log"
	"os"
	"shop/internal/db"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	if err := seed(); err != nil {
		log.Fatal(err)
	}
	log.Println("демоданные готовы")
}

func seed() error {
	accounts := []struct{ email, name, role, passwordEnv string }{
		{"admin@shop.test", "Демо-администратор", "admin", "DEMO_ADMIN_PASSWORD"},
		{"client@shop.test", "Демо-покупатель", "client", "DEMO_CLIENT_PASSWORD"},
	}
	for _, account := range accounts {
		if len(os.Getenv(account.passwordEnv)) < 8 {
			return fmt.Errorf("%s: задайте пароль длиной от 8 символов", account.passwordEnv)
		}
	}
	database, err := db.New(os.Getenv("DATABASE_URL"))
	if err != nil {
		return fmt.Errorf("не удалось подключиться к PostgreSQL или применить миграции")
	}
	defer database.Close()
	tx, err := database.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`SELECT pg_advisory_xact_lock(48637300)`); err != nil {
		return err
	}
	for _, account := range accounts {
		hash, err := bcrypt.GenerateFromPassword([]byte(os.Getenv(account.passwordEnv)), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		_, err = tx.Exec(`INSERT INTO users(email,name,role,password_hash) VALUES($1,$2,$3,$4) ON CONFLICT(email) DO NOTHING`, account.email, account.name, account.role, string(hash))
		if err != nil {
			return err
		}
	}
	products := []struct {
		name, desc, category, size string
		price, stock               int
	}{
		{"Демо-футболка", "Хлопковая футболка", "Футболки", "S,M,L", 1490, 12},
		{"Демо-худи", "Худи с капюшоном", "Худи", "M,L,XL", 2990, 5},
		{"Демо-кепка", "Кепка с регулируемой застёжкой", "Аксессуары", "One Size", 990, 8},
	}
	for _, p := range products {
		_, err := tx.Exec(`INSERT INTO products(name,description,category,size,price,stock) SELECT $1,$2,$3,$4,$5,$6 WHERE NOT EXISTS (SELECT 1 FROM products WHERE name = $1)`, p.name, p.desc, p.category, p.size, p.price, p.stock)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}
