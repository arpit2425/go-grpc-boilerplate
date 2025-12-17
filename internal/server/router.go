package server

import (
	"net/http"

	"url/internal/config"
	"url/internal/controllers"
	"url/internal/repositories"
	"url/internal/routes"
	"url/internal/services"
)

func NewRouter(cfg *config.Config) http.Handler {
	mux := http.NewServeMux()

	// health
	healthService := services.NewHealthService(cfg)
	healthController := controllers.NewHealthController(healthService)
	routes.RegisterHealthRoutes(mux, healthController)

	// user
	userRepo := repositories.NewUserRepository()
	userService := services.NewUserService(userRepo, cfg)
	userController := controllers.NewUserController(userService)
	routes.RegisterUserRoutes(mux, userController)

	return mux
}
