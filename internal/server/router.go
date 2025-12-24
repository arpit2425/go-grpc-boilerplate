package server

import (
	"log"
	"net/http"

	"url/internal/config"
	"url/internal/controllers"
	"url/internal/dao"
	"url/internal/db"
	"url/internal/routes"
	"url/internal/services"
)

func NewRouter(cfg *config.Config) http.Handler {
	mux := http.NewServeMux()

	// health
	healthService := services.NewHealthService(cfg)
	healthController := controllers.NewHealthController(healthService)
	routes.RegisterHealthRoutes(mux, healthController)
	productService := services.NewProductService()
	productController := controllers.NewProductController(productService)
	routes.RegisterProductRoutes(mux, productController)

	// user
	client, err := db.NewMongoClient(cfg.MongoURI)
	if err != nil {
		log.Fatal(err)
	}
	database := client.Database(cfg.MongoDB)
	userRepo := dao.NewUserDAO(database)

	userService := services.NewUserService(userRepo, cfg)
	userController := controllers.NewUserController(userService)
	routes.RegisterUserRoutes(mux, userController)

	return CORSMiddleware(mux)
}
