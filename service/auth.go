package service

import (
	"errors"
	"typing-backend/models"
)

func RegisterUser(user models.RegisterUserRequest) (models.RegisterUserResponse, error) {
	if len(user.Email) < 4 {
		return models.RegisterUserResponse{}, errors.New("Email слишком короткий")
	}

	result := models.RegisterUserResponse{
		Id:    "21",
		Email: user.Email,
	}
	return result, nil
}

func LoginUser(user models.LoginUserRequest) (models.LoginUserResponse, error) {
	if len(user.Email) < 4 {
		return models.LoginUserResponse{}, errors.New("Email слишком короткий")
	}
	result := models.LoginUserResponse{
		Id:    "21",
		Email: user.Email,
	}
	return result, nil
}
