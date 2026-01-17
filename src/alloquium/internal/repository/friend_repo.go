package repository

import (
	"context"

	"github.com/theduardomaciel/alloquium/internal/domain"
)

func (r *PostgresRepository) AddFriend(ctx context.Context, userID, friendID string) error {
	_, err := r.DB.ExecContext(ctx, `
		INSERT INTO user_friends (user_id, friend_id, status, created_at, updated_at)
		VALUES ($1, $2, $3, NOW(), NOW())
		ON CONFLICT DO NOTHING
	`, userID, friendID, domain.FriendStatusPending)
	return err
}

func (r *PostgresRepository) AcceptFriend(ctx context.Context, userID, friendID string) error {
	_, err := r.DB.ExecContext(ctx, `
		UPDATE user_friends
		SET status = $1, accepted_at = NOW(), updated_at = NOW()
		WHERE user_id = $2 AND friend_id = $3
	`, domain.FriendStatusAccepted, friendID, userID)
	if err != nil {
		return err
	}
	_, err = r.DB.ExecContext(ctx, `
		INSERT INTO user_friends (user_id, friend_id, status, created_at, updated_at, accepted_at)
		VALUES ($1, $2, $3, NOW(), NOW(), NOW())
		ON CONFLICT DO NOTHING
	`, userID, friendID, domain.FriendStatusAccepted)
	return err
}

func (r *PostgresRepository) ListFriends(ctx context.Context, userID string) ([]domain.UserFriend, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT user_id, friend_id, status, created_at, updated_at, accepted_at
		FROM user_friends
		WHERE user_id = $1
		ORDER BY updated_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var friends []domain.UserFriend
	for rows.Next() {
		var friend domain.UserFriend
		if err := rows.Scan(&friend.UserID, &friend.FriendID, &friend.Status, &friend.CreatedAt, &friend.UpdatedAt, &friend.AcceptedAt); err != nil {
			return nil, err
		}
		friends = append(friends, friend)
	}
	return friends, nil
}
