package domain

import "time"

type User struct {
	ID        string
	Name      string
	Username  string
	Email     string
	ImageURL  string
	CreatedAt time.Time
}

type UserSession struct {
	ID               string
	UserID           string
	RefreshTokenHash string
	ReplacedBy       *string
	ReplacedAt       *time.Time
	RevokedAt        *time.Time
	ExpiresAt        time.Time
	CreatedAt        time.Time
	UserAgent        string
	IPAddress        string
}

type UserOAuthIdentity struct {
	ID             string
	UserID         string
	Provider       string
	ProviderUserID string
	Email          string
	Name           string
	AvatarURL      string
	CreatedAt      time.Time
}

type FriendStatus string

const (
	FriendStatusPending  FriendStatus = "pending"
	FriendStatusAccepted FriendStatus = "accepted"
)

type UserFriend struct {
	UserID     string
	FriendID   string
	Status     FriendStatus
	CreatedAt  time.Time
	UpdatedAt  time.Time
	AcceptedAt *time.Time
}

type UserRanking struct {
	ID        string
	UserID    string
	MediaType MediaType
	CreatedAt time.Time
}

type UserRankingItem struct {
	RankingID string
	MediaID   string
	Position  int
	CreatedAt time.Time
}
