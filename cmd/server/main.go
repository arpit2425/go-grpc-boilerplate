package main

import (
	"log"
	"net/http"

	"url/internal/config"
	"url/internal/server"
)

func main() {
	cfg := config.Load()
	handler := server.NewRouter(cfg)

	addr := ":" + cfg.AppPort
	log.Printf("%s running on %s\n", cfg.AppName, cfg.AppPort)

	log.Fatal(http.ListenAndServe(addr, handler))
}
