package repository

import (
	"context"
	"typing-backend/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) GetUser(ctx context.Context, email string) (*model.User, error) {
	user := &model.User{}

	row := r.db.QueryRow(ctx, "SELECT id, email, password_hash, created_at FROM users WHERE email = $1", email)
	err := row.Scan(&user.ID, &user.Email, &user.PasswordHash, &user.CreatedAt)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *UserRepository) DeleteUser(ctx context.Context, email string) (bool, error) {
	_, err := r.db.Exec(ctx, "DELETE FROM users WHERE email = $1", email)
	if err != nil {
		return false, err
	}

	return true, nil
}
