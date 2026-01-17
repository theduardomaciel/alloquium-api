package service

import (
	"context"

	"github.com/theduardomaciel/alloquium/internal/domain"
	"github.com/theduardomaciel/alloquium/internal/repository"
)

type FriendService struct {
	repo *repository.PostgresRepository
}

func NewFriendService(repo *repository.PostgresRepository) *FriendService {
	return &FriendService{repo: repo}
}

func (s *FriendService) Request(ctx context.Context, userID, friendID string) error {
	return s.repo.AddFriend(ctx, userID, friendID)
}

func (s *FriendService) Accept(ctx context.Context, userID, friendID string) error {
	return s.repo.AcceptFriend(ctx, userID, friendID)
}

func (s *FriendService) List(ctx context.Context, userID string) ([]domain.UserFriend, error) {
	return s.repo.ListFriends(ctx, userID)
}
