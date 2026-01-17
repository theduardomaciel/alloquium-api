package domain

import "time"

type MediaType string

type MediaSource string

type ImageType string

type ProducerRole string

const (
	MediaTypeMovie  MediaType = "movie"
	MediaTypeSeries MediaType = "series"
	MediaTypeGame   MediaType = "game"
	MediaTypeAlbum  MediaType = "album"
	MediaTypeBook   MediaType = "book"
)

const (
	SourceTMDB MediaSource = "tmdb"
	SourceIGDB MediaSource = "igdb"
)

const (
	ImagePoster    ImageType = "poster"
	ImageBackdrop  ImageType = "backdrop"
	ImageThumbnail ImageType = "thumbnail"
)

const (
	ProducerRoleProducer    ProducerRole = "producer"
	ProducerRoleDistributor ProducerRole = "distributor"
)

type Media struct {
	ID            string
	Type          MediaType
	Title         string
	OriginalTitle string
	Description   string
	ReleaseDate   *time.Time
	Language      string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type MediaExternalRef struct {
	ID         string
	MediaID    string
	Source     MediaSource
	ExternalID string
	URL        string
	CreatedAt  time.Time
}

type MediaImage struct {
	ID         string
	MediaID    string
	Type       ImageType
	SourceURL  string
	StorageURL string
	Width      int
	Height     int
	CreatedAt  time.Time
}

type MediaSearchResult struct {
	ExternalSource   MediaSource
	ExternalID       string
	Media            Media
	Genres           []string
	Countries        []string
	Producers        []Producer
	Distributors     []Producer
	Platforms        []StreamingPlatform
	Images           []MediaImage
	CriticReviews    []CriticReview
	UserReviews      []UserReview
	AverageUserScore float64
}

type Producer struct {
	Name string
	URL  string
}

type StreamingPlatform struct {
	Name     string
	URL      string
	ImageURL string
}

type CriticReview struct {
	Source  string
	Author  string
	Rating  float64
	Summary string
	URL     string
}

type UserReview struct {
	ID          string
	MediaID     string
	UserID      string
	Rating      float64
	Comment     string
	Rank        *int
	Likes       int
	PublishedAt time.Time
}
