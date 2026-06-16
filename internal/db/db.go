package db

import (
	"database/sql"
	"log/slog"
	"os"
	"path/filepath"
	"sort"

	_ "github.com/mattn/go-sqlite3"
)

func New() *sql.DB {
	path := os.Getenv("DB_PATH")
	if path == "" {
		path = "shop.db"
	}

	db, err := sql.Open("sqlite3", path+"?_foreign_keys=on&_loc=UTC")
	if err != nil {
		slog.Error("не удалось открыть БД", "error", err)
		os.Exit(1)
	}
	if err := db.Ping(); err != nil {
		slog.Error("не удалось подключиться к БД", "error", err)
		os.Exit(1)
	}
	if err := migrate(db); err != nil {
		slog.Error("не удалось применить миграции", "error", err)
		os.Exit(1)
	}
	return db
}

func migrate(db *sql.DB) error {
	files, err := filepath.Glob("migrations/*.sql")
	if err != nil {
		return err
	}
	sort.Strings(files)
	for _, f := range files {
		content, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		if _, err := db.Exec(string(content)); err != nil {
			return err
		}
		slog.Info("миграция применена", "file", f)
	}
	return nil
}
