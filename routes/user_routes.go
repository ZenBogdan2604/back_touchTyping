package routes

import (
	"typing-backend/handlers"

	"github.com/labstack/echo/v4"
)

func SetupUserRoutes(e *echo.Echo) {
	routes := e.Group("/user")

	routes.GET("", handlers.GetUser)
	routes.DELETE("", handlers.DeleteUserHandler)
}
