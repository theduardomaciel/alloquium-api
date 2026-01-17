package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/theduardomaciel/alloquium/internal/domain"
)

var ErrMediaNotFound = errors.New("media not found")

func (r *PostgresRepository) SearchMedia(ctx context.Context, query string, mediaType domain.MediaType, limit int) ([]domain.Media, error) {
	if limit <= 0 {
		limit = 20
	}
	args := []interface{}{"%" + query + "%"}
	condition := "title ILIKE $1"
	if mediaType != "" {
		condition += " AND type = $2"
		args = append(args, mediaType)
	}
	querySQL := "SELECT id, type, title, original_title, description, release_date, language, created_at, updated_at FROM media WHERE " + condition + " ORDER BY created_at DESC LIMIT $" + itoa(len(args)+1)
	args = append(args, limit)
	rows, err := r.DB.QueryContext(ctx, querySQL, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var results []domain.Media
	for rows.Next() {
		var media domain.Media
		if err := rows.Scan(&media.ID, &media.Type, &media.Title, &media.OriginalTitle, &media.Description, &media.ReleaseDate, &media.Language, &media.CreatedAt, &media.UpdatedAt); err != nil {
			return nil, err
		}
		results = append(results, media)
	}
	return results, nil
}

func (r *PostgresRepository) GetMediaByID(ctx context.Context, id string) (domain.Media, error) {
	row := r.DB.QueryRowContext(ctx, `
		SELECT id, type, title, original_title, description, release_date, language, created_at, updated_at
		FROM media
		WHERE id = $1
	`, id)
	var media domain.Media
	if err := row.Scan(&media.ID, &media.Type, &media.Title, &media.OriginalTitle, &media.Description, &media.ReleaseDate, &media.Language, &media.CreatedAt, &media.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Media{}, ErrMediaNotFound
		}
		return domain.Media{}, err
	}
	return media, nil
}

func (r *PostgresRepository) FindMediaByExternalRef(ctx context.Context, source domain.MediaSource, externalID string) (domain.Media, bool, error) {
	row := r.DB.QueryRowContext(ctx, `
		SELECT m.id, m.type, m.title, m.original_title, m.description, m.release_date, m.language, m.created_at, m.updated_at
		FROM media m
		JOIN media_external_ref e ON e.media_id = m.id
		WHERE e.source = $1 AND e.external_id = $2
	`, source, externalID)
	var media domain.Media
	if err := row.Scan(&media.ID, &media.Type, &media.Title, &media.OriginalTitle, &media.Description, &media.ReleaseDate, &media.Language, &media.CreatedAt, &media.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Media{}, false, nil
		}
		return domain.Media{}, false, err
	}
	return media, true, nil
}

func (r *PostgresRepository) InsertMedia(ctx context.Context, media domain.Media) (string, error) {
	mediaID := uuid.NewString()
	_, err := r.DB.ExecContext(ctx, `
		INSERT INTO media (id, type, title, original_title, description, release_date, language, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW(), NOW())
	`, mediaID, media.Type, media.Title, media.OriginalTitle, media.Description, media.ReleaseDate, media.Language)
	if err != nil {
		return "", err
	}
	return mediaID, nil
}

func (r *PostgresRepository) InsertExternalRef(ctx context.Context, mediaID string, source domain.MediaSource, externalID string, url string) error {
	_, err := r.DB.ExecContext(ctx, `
		INSERT INTO media_external_ref (id, media_id, source, external_id, url, created_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
	`, uuid.NewString(), mediaID, source, externalID, url)
	return err
}

func (r *PostgresRepository) InsertMediaImages(ctx context.Context, mediaID string, images []domain.MediaImage) error {
	for _, image := range images {
		_, err := r.DB.ExecContext(ctx, `
			INSERT INTO media_image (id, media_id, type, source_url, storage_url, width, height, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
		`, uuid.NewString(), mediaID, image.Type, image.SourceURL, image.StorageURL, image.Width, image.Height)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *PostgresRepository) ListMediaImages(ctx context.Context, mediaID string) ([]domain.MediaImage, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT id, media_id, type, source_url, storage_url, width, height, created_at
		FROM media_image WHERE media_id = $1
	`, mediaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var images []domain.MediaImage
	for rows.Next() {
		var image domain.MediaImage
		if err := rows.Scan(&image.ID, &image.MediaID, &image.Type, &image.SourceURL, &image.StorageURL, &image.Width, &image.Height, &image.CreatedAt); err != nil {
			return nil, err
		}
		images = append(images, image)
	}
	return images, nil
}

func (r *PostgresRepository) InsertMediaGenres(ctx context.Context, mediaID string, genres []string) error {
	for _, genre := range genres {
		_, err := r.DB.ExecContext(ctx, `
			INSERT INTO media_genre (media_id, genre) VALUES ($1, $2)
			ON CONFLICT DO NOTHING
		`, mediaID, genre)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *PostgresRepository) ListMediaGenres(ctx context.Context, mediaID string) ([]string, error) {
	rows, err := r.DB.QueryContext(ctx, `SELECT genre FROM media_genre WHERE media_id = $1`, mediaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var genres []string
	for rows.Next() {
		var genre string
		if err := rows.Scan(&genre); err != nil {
			return nil, err
		}
		genres = append(genres, genre)
	}
	return genres, nil
}

func (r *PostgresRepository) InsertMediaCountries(ctx context.Context, mediaID string, countries []string) error {
	for _, country := range countries {
		_, err := r.DB.ExecContext(ctx, `
			INSERT INTO media_country (media_id, country) VALUES ($1, $2)
			ON CONFLICT DO NOTHING
		`, mediaID, country)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *PostgresRepository) ListMediaCountries(ctx context.Context, mediaID string) ([]string, error) {
	rows, err := r.DB.QueryContext(ctx, `SELECT country FROM media_country WHERE media_id = $1`, mediaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var countries []string
	for rows.Next() {
		var country string
		if err := rows.Scan(&country); err != nil {
			return nil, err
		}
		countries = append(countries, country)
	}
	return countries, nil
}

func (r *PostgresRepository) InsertMediaProducers(ctx context.Context, mediaID string, role domain.ProducerRole, producers []domain.Producer) error {
	for _, producer := range producers {
		_, err := r.DB.ExecContext(ctx, `
			INSERT INTO media_producer (media_id, role, name, url)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT DO NOTHING
		`, mediaID, role, producer.Name, producer.URL)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *PostgresRepository) ListMediaProducers(ctx context.Context, mediaID string, role domain.ProducerRole) ([]domain.Producer, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT name, url FROM media_producer WHERE media_id = $1 AND role = $2
	`, mediaID, role)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var producers []domain.Producer
	for rows.Next() {
		var producer domain.Producer
		if err := rows.Scan(&producer.Name, &producer.URL); err != nil {
			return nil, err
		}
		producers = append(producers, producer)
	}
	return producers, nil
}

func (r *PostgresRepository) InsertMediaPlatforms(ctx context.Context, mediaID string, platforms []domain.StreamingPlatform) error {
	for _, platform := range platforms {
		_, err := r.DB.ExecContext(ctx, `
			INSERT INTO media_platform (media_id, name, url, image_url)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT DO NOTHING
		`, mediaID, platform.Name, platform.URL, platform.ImageURL)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *PostgresRepository) ListMediaPlatforms(ctx context.Context, mediaID string) ([]domain.StreamingPlatform, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT name, url, image_url FROM media_platform WHERE media_id = $1
	`, mediaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var platforms []domain.StreamingPlatform
	for rows.Next() {
		var platform domain.StreamingPlatform
		if err := rows.Scan(&platform.Name, &platform.URL, &platform.ImageURL); err != nil {
			return nil, err
		}
		platforms = append(platforms, platform)
	}
	return platforms, nil
}

func itoa(value int) string {
	return fmt.Sprintf("%d", value)
}
