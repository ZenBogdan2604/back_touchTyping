package main

import (
	"fmt"
	"typing-backend/database"
	"typing-backend/repository"
	routes "typing-backend/route"
	"typing-backend/service"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Error loading .env file")
	}

	dbPool := database.InitDb()
	defer dbPool.Close()

	e := echo.New()

	e.Pre(middleware.RemoveTrailingSlash())
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	userRepo := repository.NewUserRepository(dbPool)

	authService := service.NewAuthService(userRepo)
	userService := service.NewUserService(userRepo)

	// Init Routes
	// e.GET("/swagger/*", echoSwagger.WrapHandler)
	routes.SetupAuthRoutes(e, authService)
	routes.SetupUserRoutes(e, userService)

	e.Logger.Fatal(e.Start(":3000"))
}
