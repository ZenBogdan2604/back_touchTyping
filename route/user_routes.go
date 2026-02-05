package routes

import (
	"typing-backend/handler"
	"typing-backend/service"

	"github.com/labstack/echo/v4"
)

func SetupUserRoutes(e *echo.Echo, userService *service.UserService) {
	userHandler := &handler.UserHandler{Service: userService}

	routes := e.Group("/user")
	routes.POST("", userHandler.GetUser)
	// routes.DELETE("", userHandler.DeleteUserHandler)
}
