package handlers

import (
	"net/http"
	"typing-backend/models"
	"typing-backend/service"

	"github.com/labstack/echo/v4"
)

func RegisterUser(c echo.Context) error {
	var user models.RegisterUserRequest

	if err := c.Bind(&user); err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Некорректные данные при регистрации пользователя"})
	}

	newUser, err := service.RegisterUser(user)
	if err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Ошибка при создании пользователя"})
	}

	return c.JSON(http.StatusCreated, newUser)
}

func LoginUser(c echo.Context) error {
	var userFromJson models.LoginUserRequest

	if err := c.Bind(&userFromJson); err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Некоректные данные при авторизации пользователя"})
	}

	user, err := service.LoginUser(userFromJson)
	if err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Ошибка при создании пользователя"})
	}
	return c.JSON(http.StatusOK, user)
}
