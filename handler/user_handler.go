package handler

import (
	"net/http"
	"typing-backend/model"
	"typing-backend/service"

	"github.com/labstack/echo/v4"
)

type UserHandler struct {
	Service *service.UserService
}

func (h *UserHandler) GetUser(c echo.Context) error {
	var user model.User

	if err := c.Bind(&user); err != nil {
		return c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "Некорректные данные при получении пользователя"})
	}
	ctx := c.Request().Context()
	getUser, err := h.Service.GetUser(ctx, user.Email)
	if err != nil {
		return c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: err.Error()})
	}

	return c.JSON(http.StatusOK, getUser)
}

func (h *UserHandler) DeleteUserHandler(c echo.Context) error {
	idParam := c.Param("id")

	ctx := c.Request().Context()
	_, err := h.Service.DeleteUser(ctx, idParam)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: err.Error()})
	}

	return c.JSON(http.StatusOK, model.SuccessResponse{Message: "Пользователь успешно удален"})
}
