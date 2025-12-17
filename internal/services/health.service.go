package services

import (
	"context"
	"log"
	"url/internal/config"
)

type HealthService interface {
	Check(ctx context.Context) (string, error)
}

type healthService struct {
	cfg *config.Config
}

func NewHealthService(cfg *config.Config) HealthService {
	return &healthService{cfg: cfg}
}

func (s *healthService) Check(ctx context.Context) (string, error) {
	log.Printf("Checking health for %s", s.cfg.AppName)
	return "SERVING", nil
}
