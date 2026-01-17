package service

import (
	"context"

	"github.com/theduardomaciel/alloquium/internal/domain"
	"github.com/theduardomaciel/alloquium/internal/repository"
)

type ReviewService struct {
	repo *repository.PostgresRepository
}

func NewReviewService(repo *repository.PostgresRepository) *ReviewService {
	return &ReviewService{repo: repo}
}

func (s *ReviewService) Create(ctx context.Context, review domain.UserReview) (domain.UserReview, error) {
	return s.repo.CreateUserReview(ctx, review)
}
