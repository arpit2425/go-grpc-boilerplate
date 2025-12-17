package server

import (
	"net/http"

	"url/internal/controllers"
	"url/internal/repositories"
	"url/internal/routes"
	"url/internal/services"
)

func NewRouter() http.Handler {
	mux := http.NewServeMux()

	// --- User module wiring ---
	userRepo := repositories.NewUserRepository()
	userService := services.NewUserService(userRepo)
	userController := controllers.NewUserController(userService)
	healthService := services.NewHealthService()
	healthController := controllers.NewHealthController(healthService)
	routes.RegisterHealthRoutes(mux, healthController)
	routes.RegisterUserRoutes(mux, userController)

	return mux
}
