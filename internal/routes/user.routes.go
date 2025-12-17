package routes

import (
	"net/http"

	userpbconnect "url/internal/proto/user/v1/userpbconnect"
	"url/internal/controllers"
)

func RegisterUserRoutes(
	mux *http.ServeMux,
	controller *controllers.UserController,
) {
	path, handler := userpbconnect.NewUserServiceHandler(controller)
	mux.Handle(path, handler)
}
