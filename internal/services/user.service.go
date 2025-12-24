package services

import (
	"context"
	"fmt"
	"log"

	"url/internal/config"
	"url/internal/models"
	"url/internal/repositories"
)

type UserService interface {
	GetUser(ctx context.Context, id string) (*models.User, error)
	CreateUser(ctx context.Context, name string) (*models.User, error)
	GetUsers(ctx context.Context) ([]*models.User,error)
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

func (s *userService) CreateUser(ctx context.Context, name string) (*models.User, error) {
	user := &models.User{
		Name: name,
	}
	log.Printf("Creating user %s for %s", user.ID, s.cfg.AppName)
	err := s.repo.Create(ctx, user)
	if err != nil {
		return nil, err
	}
	fmt.Println(user)
	return user, nil
}
func (s *userService) GetUsers(ctx context.Context) ([]*models.User,error){
	return s.repo.Find(ctx)
}