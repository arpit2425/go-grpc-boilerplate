package main

import (
	"log"
	"net/http"

	"url/internal/server"
)

func main() {
	handler := server.NewRouter()

	log.Println("ConnectRPC server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}
