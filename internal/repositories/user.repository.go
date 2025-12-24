package repositories

import (
	"context"

	"url/internal/models"
)

type UserRepository interface {
	FindByID(ctx context.Context, id string) (*models.User, error)
	Create(ctx context.Context, user *models.User) error
	Find(ctx context.Context) ([]*models.User,error)
}
