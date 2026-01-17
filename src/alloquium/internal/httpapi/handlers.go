package httpapi

import (
	"github.com/theduardomaciel/alloquium/internal/auth"
	"github.com/theduardomaciel/alloquium/internal/service"
)

type Handlers struct {
	AuthService    *service.AuthService
	MediaService   *service.MediaService
	ReviewService  *service.ReviewService
	RankingService *service.RankingService
	FriendService  *service.FriendService
	UserService    *service.UserService
	JWTManager     *auth.JWTManager
}

const (
	ratingScaleMin = 0
	ratingScaleMax = 10
)
