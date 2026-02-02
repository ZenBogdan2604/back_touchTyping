package main

import (
	_ "typing-backend/docs"
	"typing-backend/routes"

	echoSwagger "github.com/swaggo/echo-swagger"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	// database.Init()
	e := echo.New()

	e.Pre(middleware.RemoveTrailingSlash())
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	// Init Routes
	e.GET("/swagger/*", echoSwagger.WrapHandler)
	routes.SetupAuthRoutes(e)
	routes.SetupUserRoutes(e)

	e.Logger.Fatal(e.Start(":3000"))
}
