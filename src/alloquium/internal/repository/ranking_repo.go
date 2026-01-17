package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/theduardomaciel/alloquium/internal/domain"
)

func (r *PostgresRepository) GetOrCreateRanking(ctx context.Context, userID string, mediaType domain.MediaType) (domain.UserRanking, error) {
	row := r.DB.QueryRowContext(ctx, `
		SELECT id, user_id, media_type, created_at
		FROM user_rankings
		WHERE user_id = $1 AND media_type = $2
	`, userID, mediaType)
	var ranking domain.UserRanking
	if err := row.Scan(&ranking.ID, &ranking.UserID, &ranking.MediaType, &ranking.CreatedAt); err == nil {
		return ranking, nil
	}
	rankingID := uuid.NewString()
	_, err := r.DB.ExecContext(ctx, `
		INSERT INTO user_rankings (id, user_id, media_type, created_at)
		VALUES ($1, $2, $3, NOW())
	`, rankingID, userID, mediaType)
	if err != nil {
		return domain.UserRanking{}, err
	}
	return domain.UserRanking{ID: rankingID, UserID: userID, MediaType: mediaType, CreatedAt: time.Now()}, nil
}

func (r *PostgresRepository) ReplaceRankingItems(ctx context.Context, rankingID string, items []domain.UserRankingItem) error {
	_, err := r.DB.ExecContext(ctx, `DELETE FROM user_ranking_items WHERE ranking_id = $1`, rankingID)
	if err != nil {
		return err
	}
	for _, item := range items {
		_, err := r.DB.ExecContext(ctx, `
			INSERT INTO user_ranking_items (ranking_id, media_id, position, created_at)
			VALUES ($1, $2, $3, NOW())
		`, rankingID, item.MediaID, item.Position)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *PostgresRepository) ListRankingItems(ctx context.Context, rankingID string) ([]domain.UserRankingItem, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT ranking_id, media_id, position, created_at
		FROM user_ranking_items
		WHERE ranking_id = $1
		ORDER BY position ASC
	`, rankingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []domain.UserRankingItem
	for rows.Next() {
		var item domain.UserRankingItem
		if err := rows.Scan(&item.RankingID, &item.MediaID, &item.Position, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}
