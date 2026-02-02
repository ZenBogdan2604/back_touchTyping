package handlers

import (
	"net/http"
	"strconv"
	"typing-backend/models"
	"typing-backend/service"

	"github.com/labstack/echo/v4"
)

func GetUser(c echo.Context) error {
	token := c.QueryParam("access_token")
	if len(token) == 0 {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "access_token отсутствует"})
	}

	user := models.User{
		ID:    123,
		Name:  "asdf",
		Email: "asdf@gmail.com",
	}
	return c.JSON(http.StatusOK, user)
}

// DeleteUserHandler godoc
// @Summary      Удалить пользователя
// @Description  Удаляет запись пользователя из базы данных по его ID
// @Tags         users
// @Param        id   path      int  true  "ID пользователя"
// @Success      204  {string}  string "No Content"
// @Failure      400  {object}  models.ErrorResponse
// @Failure      500  {object}  models.ErrorResponse
// @Router       /users/{id} [delete]

func DeleteUserHandler(c echo.Context) error {
	idParam := c.Param("id")
	id, _ := strconv.Atoi(idParam)

	err := service.DeleteUser(id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
	}

	return c.NoContent(http.StatusNoContent)
}
