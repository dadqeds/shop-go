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
	result, err := r.db.Exec(
		`INSERT INTO users (email, password_hash, name, role, balance)
		 VALUES (?, ?, ?, ?, ?)`,
		user.Email, user.PasswordHash, user.Name, user.Role, user.Balance,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *UserRepository) GetByEmail(email string) (*model.User, error) {
	user := &model.User{}
	err := r.db.QueryRow(
		`SELECT id, email, password_hash, name, role, balance, created_at
		 FROM users WHERE email = ?`, email,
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
		 FROM users WHERE id = ?`, id,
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
		`SELECT id, email, name, role, balance, created_at FROM users LIMIT ? OFFSET ?`,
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
		`UPDATE users SET balance = balance + ? WHERE id = ?`, amount, id,
	)
	return err
}

func (r *UserRepository) UpdateProfile(id int64, name, passwordHash string) error {
	_, err := r.db.Exec(
		`UPDATE users SET name = ?, password_hash = ? WHERE id = ?`,
		name, passwordHash, id,
	)
	return err
}
