package service

import (
	"context"

	"github.com/theduardomaciel/alloquium/internal/domain"
	"github.com/theduardomaciel/alloquium/internal/repository"
)

type RankingService struct {
	repo *repository.PostgresRepository
}

func NewRankingService(repo *repository.PostgresRepository) *RankingService {
	return &RankingService{repo: repo}
}

func (s *RankingService) SetRanking(ctx context.Context, userID string, mediaType domain.MediaType, items []domain.UserRankingItem) (domain.UserRanking, error) {
	ranking, err := s.repo.GetOrCreateRanking(ctx, userID, mediaType)
	if err != nil {
		return domain.UserRanking{}, err
	}
	for i := range items {
		items[i].RankingID = ranking.ID
	}
	if err := s.repo.ReplaceRankingItems(ctx, ranking.ID, items); err != nil {
		return domain.UserRanking{}, err
	}
	return ranking, nil
}

func (s *RankingService) GetRanking(ctx context.Context, userID string, mediaType domain.MediaType) (domain.UserRanking, []domain.UserRankingItem, error) {
	ranking, err := s.repo.GetOrCreateRanking(ctx, userID, mediaType)
	if err != nil {
		return domain.UserRanking{}, nil, err
	}
	items, err := s.repo.ListRankingItems(ctx, ranking.ID)
	if err != nil {
		return domain.UserRanking{}, nil, err
	}
	return ranking, items, nil
}
