package repositories

import (
	"context"

	"url/internal/models"
)

type UserRepository interface {
	FindByID(ctx context.Context, id string) (*models.User, error)
}

type InMemoryUserRepository struct{}

func NewUserRepository() UserRepository {
	return &InMemoryUserRepository{}
}

func (r *InMemoryUserRepository) FindByID(
	ctx context.Context,
	id string,
) (*models.User, error) {
	return &models.User{ID: id, Name: "Arpit"}, nil
}
