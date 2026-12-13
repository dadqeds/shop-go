package repository

import (
	"database/sql"
	"shop/internal/model"
	"time"
)

type TokenRepository struct {
	db *sql.DB
}

func NewTokenRepository(db *sql.DB) *TokenRepository {
	return &TokenRepository{db: db}
}

func (r *TokenRepository) Create(userID int64, token string, expiresAt time.Time) error {
	_, err := r.db.Exec(
		`INSERT INTO refresh_tokens(user_id, token, expires_at) VALUES($1, $2, $3)`,
		userID, token, expiresAt,
	)
	return err
}

func (r *TokenRepository) GetByToken(token string) (*model.RefreshToken, error) {
	rt := &model.RefreshToken{}
	err := r.db.QueryRow(
		`SELECT id, user_id, token, expires_at FROM refresh_tokens WHERE token = $1`, token,
	).Scan(&rt.ID, &rt.UserID, &rt.Token, &rt.ExpiresAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return rt, err
}

func (r *TokenRepository) Delete(token string) error {
	_, err := r.db.Exec(`DELETE FROM refresh_tokens WHERE token = $1`, token)
	return err
}

func (r *TokenRepository) DeleteExpired() error {
	_, err := r.db.Exec(`DELETE FROM refresh_tokens WHERE expires_at < $1`, time.Now().UTC())
	return err
}
