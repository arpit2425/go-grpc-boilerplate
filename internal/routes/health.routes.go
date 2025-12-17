package routes

import (
	"log"
	"net/http"

	"url/internal/controllers"
	healthpbconnect "url/internal/proto/health/v1/healthpbconnect"
)

func RegisterHealthRoutes(
	mux *http.ServeMux,
	controller *controllers.HealthController,
) {
	path, handler := healthpbconnect.NewHealthServiceHandler(controller)
	// 🔴 ADD THIS
	log.Println("REGISTERING HEALTH RPC PATH:", path)
	mux.Handle(path, handler)
}
