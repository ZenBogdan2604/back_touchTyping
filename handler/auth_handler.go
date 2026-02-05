package handler

import (
	"net/http"
	"typing-backend/model"
	"typing-backend/service"

	"github.com/labstack/echo/v4"
)

type AuthHandler struct {
	Service *service.AuthService
}

func (h *AuthHandler) RegisterUser(c echo.Context) error {
	var user model.RegisterUserRequest

	if err := c.Bind(&user); err != nil {
		return c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "Некорректные данные при регистрации пользователя"})
	}

	ctx := c.Request().Context()
	newUser, err := h.Service.RegisterUser(ctx, user)
	if err != nil {
		return c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: err.Error()})
	}

	return c.JSON(http.StatusCreated, newUser)
}

func (h *AuthHandler) LoginUser(c echo.Context) error {
	var userFromJson model.LoginUserRequest

	if err := c.Bind(&userFromJson); err != nil {
		return c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "Некоректные данные при авторизации пользователя"})
	}
	ctx := c.Request().Context()
	user, err := h.Service.LoginUser(ctx, userFromJson)
	if err != nil {
		return c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: err.Error()})
	}

	return c.JSON(http.StatusOK, user)
}
