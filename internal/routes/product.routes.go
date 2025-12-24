package routes

import (
	"log"
	"net/http"

	"url/internal/controllers"
	procpbconnect "url/internal/proto/product/v1/healthpbconnect"
)

func RegisterProductRoutes(
	mux *http.ServeMux,
	svc *controllers.ProductController,
) {
	path, handler := procpbconnect.NewProductServiceHandler(svc)
	// 🔴 ADD THIS
	log.Println("REGISTERING ProductService RPC PATH:", path)
	mux.Handle(path, handler)
}
