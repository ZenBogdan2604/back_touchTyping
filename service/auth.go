package service

import (
	"context"
	"errors"
	"typing-backend/model"
	"typing-backend/repository"
)

type AuthService struct {
	repo repository.UserRepository
}

func NewAuthService(repo *repository.UserRepository) *AuthService {
	return &AuthService{repo: *repo}
}

func (s *AuthService) RegisterUser(ctx context.Context, user model.RegisterUserRequest) (model.RegisterUserResponse, error) {
	if len(user.Email) < 4 {
		return model.RegisterUserResponse{}, errors.New("Email слишком короткий")
	}

	newUser, err := s.repo.CreateUser(ctx, user.Email, user.Password)

	return newUser, err
}

func (s *AuthService) LoginUser(ctx context.Context, user model.LoginUserRequest) (model.LoginUserResponse, error) {
	if len(user.Email) < 4 {
		return model.LoginUserResponse{}, errors.New("Email слишком короткий")
	}

	userLogin, err := s.repo.LoginUser(ctx, user.Email, user.Password)

	return userLogin, err
}
