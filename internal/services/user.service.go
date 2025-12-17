package services

import (
	"context"
	"log"

	"url/internal/config"
	"url/internal/models"
	"url/internal/repositories"
)

type UserService interface {
	GetUser(ctx context.Context, id string) (*models.User, error)
}

type userService struct {
	repo repositories.UserRepository
	cfg  *config.Config
}

func NewUserService(repo repositories.UserRepository, cfg *config.Config) UserService {
	return &userService{repo: repo, cfg: cfg}
}

func (s *userService) GetUser(
	ctx context.Context,
	id string,
) (*models.User, error) {
	log.Printf("Getting user %s for %s", id, s.cfg.AppName)
	return s.repo.FindByID(ctx, id)
}
