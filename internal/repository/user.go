package repository

import (
	"database/sql"
	"shop/internal/model"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(user model.User) (int64, error) {
	var id int64
	err := r.db.QueryRow(
		`INSERT INTO users (email, password_hash, name, role, balance)
		 VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		user.Email, user.PasswordHash, user.Name, user.Role, user.Balance,
	).Scan(&id)
	return id, err
}

func (r *UserRepository) GetByEmail(email string) (*model.User, error) {
	user := &model.User{}
	err := r.db.QueryRow(
		`SELECT id, email, password_hash, name, role, balance, created_at
		 FROM users WHERE email = $1`, email,
	).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Name, &user.Role, &user.Balance, &user.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *UserRepository) GetByID(id int64) (*model.User, error) {
	user := &model.User{}
	err := r.db.QueryRow(
		`SELECT id, email, password_hash, name, role, balance, created_at
		 FROM users WHERE id = $1`, id,
	).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Name, &user.Role, &user.Balance, &user.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *UserRepository) GetAll(limit, offset int) ([]model.User, error) {
	rows, err := r.db.Query(
		`SELECT id, email, name, role, balance, created_at FROM users LIMIT $1 OFFSET $2`,
		limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []model.User
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.ID, &u.Email, &u.Name, &u.Role, &u.Balance, &u.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

func (r *UserRepository) AddBalance(id int64, amount float64) error {
	_, err := r.db.Exec(
		`UPDATE users SET balance = balance + $1 WHERE id = $2`, amount, id,
	)
	return err
}

func (r *UserRepository) UpdateProfile(id int64, name, passwordHash string) error {
	_, err := r.db.Exec(
		`UPDATE users SET name = $1, password_hash = $2 WHERE id = $3`,
		name, passwordHash, id,
	)
	return err
}
