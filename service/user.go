package service

import (
	"context"
	"errors"
	"typing-backend/model"
	"typing-backend/repository"
)

type UserService struct {
	repo repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: *repo}
}

func (us UserService) GetUser(ctx context.Context, email string) (*model.User, error) {
	if len(email) < 2 {
		return nil, errors.New("Email слишком короткий")
	}
	return us.repo.GetUser(ctx, email)
}

func (us UserService) DeleteUser(ctx context.Context, id string) (bool, error) {
	return us.repo.DeleteUser(ctx, id)
}
