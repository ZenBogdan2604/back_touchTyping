package routes

import (
	"typing-backend/handlers"

	"github.com/labstack/echo/v4"
)

func SetupAuthRoutes(e *echo.Echo) {
	routes := e.Group("/auth")

	routes.POST("/register", handlers.RegisterUser)
	routes.POST("/login", handlers.LoginUser)
	// routes.POST("/forgot-password", handlers)
}
