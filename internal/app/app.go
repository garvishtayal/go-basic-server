package app

import (
	"github.com/garvishtayal/go_basic/internal/config"
	"github.com/garvishtayal/go_basic/internal/handlers"
	"github.com/garvishtayal/go_basic/internal/repositories"
	"github.com/garvishtayal/go_basic/internal/routes"
	"github.com/garvishtayal/go_basic/internal/services"
	"github.com/gin-gonic/gin"
)

type App struct {
	router *gin.Engine
}

func New() *App {
	db := config.NewPostgresDB()

	userRepo := repositories.NewUserGormRepository(db)
	userService := services.NewUserService(userRepo)
	userHandler := handlers.NewUserHandler(userService)

	router := gin.Default()

	routes.Register(router, routes.Handlers{
		UserHandler: userHandler,
	})

	return &App{router: router}
}

func (a *App) Run() {
	port := config.GetEnv("APP_PORT", "8080")
	a.router.Run(":" + port)
}
