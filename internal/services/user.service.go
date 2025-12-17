package services

import (
	"context"

	"url/internal/models"
	"url/internal/repositories"
)

type UserService interface {
	GetUser(ctx context.Context, id string) (*models.User, error)
}

type userService struct {
	repo repositories.UserRepository
}

func NewUserService(repo repositories.UserRepository) UserService {
	return &userService{repo: repo}
}

func (s *userService) GetUser(
	ctx context.Context,
	id string,
) (*models.User, error) {
	return s.repo.FindByID(ctx, id)
}
