package db

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

func New() *sql.DB {
    path := os.Getenv("DB_PATH")
    if path == "" {
        path = "shop.db"
    }

    db, err := sql.Open("sqlite3", path+"?_foreign_keys=on")
    if err != nil {
        log.Fatalf("не удалось открыть БД: %v", err)
    }

    if err := db.Ping(); err != nil {
        log.Fatalf("не удалось подключиться к БД: %v", err)
    }

    migrate(db)

    return db
}

func migrate(db *sql.DB) {
    sql, err := os.ReadFile("migrations/001_init.sql")
    if err != nil {
        log.Fatalf("не удалось прочитать миграцию: %v", err)
    }
    if _, err := db.Exec(string(sql)); err != nil {
        log.Fatalf("не удалось применить миграцию: %v", err)
    }
    log.Println("миграции применены")
}