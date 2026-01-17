package service

import (
	"context"

	"github.com/theduardomaciel/alloquium/internal/domain"
	"github.com/theduardomaciel/alloquium/internal/repository"
)

type UserService struct {
	repo *repository.PostgresRepository
}

func NewUserService(repo *repository.PostgresRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetByID(ctx context.Context, userID string) (domain.User, error) {
	return s.repo.GetUserByID(ctx, userID)
}
