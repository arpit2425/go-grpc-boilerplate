package controllers

import (
	"context"

	"connectrpc.com/connect"
	healthpb "url/internal/proto/health/v1"
	"url/internal/services"
)

type HealthController struct {
	service services.HealthService
}

func NewHealthController(service services.HealthService) *HealthController {
	return &HealthController{service: service}
}

func (c *HealthController) Check(
	ctx context.Context,
	req *connect.Request[healthpb.HealthCheckRequest],
) (*connect.Response[healthpb.HealthCheckResponse], error) {

	status, err := c.service.Check(ctx)
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(&healthpb.HealthCheckResponse{
		Status: status,
	}), nil
}
