package service

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/theduardomaciel/alloquium/internal/cache"
	"github.com/theduardomaciel/alloquium/internal/domain"
	"github.com/theduardomaciel/alloquium/internal/external"
	"github.com/theduardomaciel/alloquium/internal/repository"
	"github.com/theduardomaciel/alloquium/internal/storage"
)

type MediaService struct {
	repo       *repository.PostgresRepository
	cache      cache.Store
	connectors []external.Connector
	store      storage.ImageStore
}

func NewMediaService(repo *repository.PostgresRepository, cacheStore cache.Store, store storage.ImageStore, connectors ...external.Connector) *MediaService {
	return &MediaService{repo: repo, cache: cacheStore, store: store, connectors: connectors}
}

func (s *MediaService) Search(ctx context.Context, query string, mediaType domain.MediaType) ([]domain.MediaSearchResult, error) {
	normalized := normalizeQuery(query)
	localMedia, err := s.repo.SearchMedia(ctx, normalized, mediaType, 20)
	if err != nil {
		return nil, err
	}
	results := make([]domain.MediaSearchResult, 0, len(localMedia))
	for _, media := range localMedia {
		hydrated, err := s.hydrateMedia(ctx, media)
		if err != nil {
			return nil, err
		}
		results = append(results, hydrated)
	}
	if len(results) >= 3 {
		return results, nil
	}

	lockKey := "search:" + string(mediaType) + ":" + normalized
	locked, err := s.cache.TryLock(ctx, lockKey, 10*time.Second)
	if err == nil && locked {
		defer s.cache.Unlock(ctx, lockKey)
		for _, connector := range s.connectors {
			if mediaType != "" && !connector.Supports(mediaType) {
				continue
			}
			fetched, err := connector.Search(ctx, normalized, mediaType)
			if err != nil {
				continue
			}
			for _, item := range fetched {
				persisted, err := s.mergeExternalResult(ctx, item)
				if err != nil {
					continue
				}
				results = append(results, persisted)
			}
		}
	}

	return dedupeResults(results), nil
}

func (s *MediaService) GetByID(ctx context.Context, id string) (domain.MediaSearchResult, error) {
	media, err := s.repo.GetMediaByID(ctx, id)
	if err != nil {
		return domain.MediaSearchResult{}, err
	}
	return s.hydrateMedia(ctx, media)
}

func (s *MediaService) mergeExternalResult(ctx context.Context, result domain.MediaSearchResult) (domain.MediaSearchResult, error) {
	if result.ExternalSource != "" && result.ExternalID != "" {
		media, exists, err := s.repo.FindMediaByExternalRef(ctx, result.ExternalSource, result.ExternalID)
		if err != nil {
			return domain.MediaSearchResult{}, err
		}
		if exists {
			return s.hydrateMedia(ctx, media)
		}
	}
	mediaID, err := s.repo.InsertMedia(ctx, result.Media)
	if err != nil {
		return domain.MediaSearchResult{}, err
	}
	result.Media.ID = mediaID
	if result.ExternalSource != "" && result.ExternalID != "" {
		_ = s.repo.InsertExternalRef(ctx, mediaID, result.ExternalSource, result.ExternalID, "")
	}
	if len(result.Images) > 0 {
		for i := range result.Images {
			storageURL, err := s.store.UploadFromURL(ctx, result.Images[i].SourceURL, "media/"+mediaID)
			if err == nil {
				result.Images[i].StorageURL = storageURL
			}
		}
		_ = s.repo.InsertMediaImages(ctx, mediaID, result.Images)
	}
	if len(result.Genres) > 0 {
		_ = s.repo.InsertMediaGenres(ctx, mediaID, result.Genres)
	}
	if len(result.Countries) > 0 {
		_ = s.repo.InsertMediaCountries(ctx, mediaID, result.Countries)
	}
	if len(result.Producers) > 0 {
		_ = s.repo.InsertMediaProducers(ctx, mediaID, domain.ProducerRoleProducer, result.Producers)
	}
	if len(result.Distributors) > 0 {
		_ = s.repo.InsertMediaProducers(ctx, mediaID, domain.ProducerRoleDistributor, result.Distributors)
	}
	if len(result.Platforms) > 0 {
		_ = s.repo.InsertMediaPlatforms(ctx, mediaID, result.Platforms)
	}
	return s.hydrateMedia(ctx, result.Media)
}

func (s *MediaService) hydrateMedia(ctx context.Context, media domain.Media) (domain.MediaSearchResult, error) {
	genres, err := s.repo.ListMediaGenres(ctx, media.ID)
	if err != nil {
		return domain.MediaSearchResult{}, err
	}
	countries, err := s.repo.ListMediaCountries(ctx, media.ID)
	if err != nil {
		return domain.MediaSearchResult{}, err
	}
	producers, err := s.repo.ListMediaProducers(ctx, media.ID, domain.ProducerRoleProducer)
	if err != nil {
		return domain.MediaSearchResult{}, err
	}
	distributors, err := s.repo.ListMediaProducers(ctx, media.ID, domain.ProducerRoleDistributor)
	if err != nil {
		return domain.MediaSearchResult{}, err
	}
	platforms, err := s.repo.ListMediaPlatforms(ctx, media.ID)
	if err != nil {
		return domain.MediaSearchResult{}, err
	}
	images, err := s.repo.ListMediaImages(ctx, media.ID)
	if err != nil {
		return domain.MediaSearchResult{}, err
	}
	userReviews, err := s.repo.ListUserReviewsByMedia(ctx, media.ID)
	if err != nil {
		return domain.MediaSearchResult{}, err
	}
	averageScore := 0.0
	if len(userReviews) > 0 {
		for _, review := range userReviews {
			averageScore += review.Rating
		}
		averageScore = averageScore / float64(len(userReviews))
	}

	return domain.MediaSearchResult{
		Media:            media,
		Genres:           genres,
		Countries:        countries,
		Producers:        producers,
		Distributors:     distributors,
		Platforms:        platforms,
		Images:           images,
		UserReviews:      userReviews,
		AverageUserScore: averageScore,
	}, nil
}

func normalizeQuery(query string) string {
	return strings.TrimSpace(strings.ToLower(query))
}

func dedupeResults(results []domain.MediaSearchResult) []domain.MediaSearchResult {
	seen := make(map[string]bool)
	unique := make([]domain.MediaSearchResult, 0, len(results))
	for _, result := range results {
		id := result.Media.ID
		if id == "" {
			id = uuid.NewString()
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		unique = append(unique, result)
	}
	return unique
}
