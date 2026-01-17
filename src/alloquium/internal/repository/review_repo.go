package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/theduardomaciel/alloquium/internal/domain"
)

func (r *PostgresRepository) CreateUserReview(ctx context.Context, review domain.UserReview) (domain.UserReview, error) {
	review.ID = uuid.NewString()
	_, err := r.DB.ExecContext(ctx, `
		INSERT INTO user_review (id, media_id, user_id, rating, comment, rank, likes, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
	`, review.ID, review.MediaID, review.UserID, review.Rating, review.Comment, review.Rank, review.Likes)
	if err != nil {
		return domain.UserReview{}, err
	}
	review.PublishedAt = time.Now()
	return review, nil
}

func (r *PostgresRepository) ListUserReviewsByMedia(ctx context.Context, mediaID string) ([]domain.UserReview, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT id, media_id, user_id, rating, comment, rank, likes, created_at
		FROM user_review
		WHERE media_id = $1
		ORDER BY created_at DESC
	`, mediaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var reviews []domain.UserReview
	for rows.Next() {
		var review domain.UserReview
		if err := rows.Scan(&review.ID, &review.MediaID, &review.UserID, &review.Rating, &review.Comment, &review.Rank, &review.Likes, &review.PublishedAt); err != nil {
			return nil, err
		}
		reviews = append(reviews, review)
	}
	return reviews, nil
}
