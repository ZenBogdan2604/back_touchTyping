package repository

import (
	"context"
	"fmt"
	"typing-backend/model"
)

func (ur *UserRepository) CreateUser(ctx context.Context, email, password string) (model.RegisterUserResponse, error) {
	query := `INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id`

	var lastInsertId string

	err := ur.db.QueryRow(ctx, query, email, password).Scan(&lastInsertId)

	if err != nil {
		return model.RegisterUserResponse{}, fmt.Errorf("ошибка при создании юзера: %v", err)
	}

	user := model.RegisterUserResponse{
		Id:    lastInsertId,
		Email: email,
	}
	return user, nil
}

func (ur *UserRepository) LoginUser(ctx context.Context, email, password string) (model.LoginUserResponse, error) {
	user := model.LoginUserResponse{}

	query := `SELECT id, email, created_at FROM users WHERE email = $1 AND password_hash = $2`
	row := ur.db.QueryRow(ctx, query, email, password)
	err := row.Scan(&user.Id, &user.Email, &user.CreatedAt)
	if err != nil {
		return model.LoginUserResponse{}, fmt.Errorf("ошибка при авторизации юзера: %v", err)
	}

	return user, nil
}
