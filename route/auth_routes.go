package routes

import (
	"typing-backend/handler"
	"typing-backend/service"

	"github.com/labstack/echo/v4"
)

func SetupAuthRoutes(e *echo.Echo, authService *service.AuthService) {
	authHandler := &handler.AuthHandler{Service: authService}

	routes := e.Group("/auth")

	routes.POST("/register", authHandler.RegisterUser)
	routes.POST("/login", authHandler.LoginUser)
	// routes.POST("/forgot-password", handlers)
}
