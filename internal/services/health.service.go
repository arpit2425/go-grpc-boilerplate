package services

import "context"

type HealthService interface {
	Check(ctx context.Context) (string, error)
}

type healthService struct{}

func NewHealthService() HealthService {
	return &healthService{}
}

func (s *healthService) Check(ctx context.Context) (string, error) {
	// later: DB ping, cache ping, dependency checks
	return "SERVING", nil
}
