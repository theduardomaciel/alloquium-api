package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/theduardomaciel/alloquium/internal/auth"
	"github.com/theduardomaciel/alloquium/internal/domain"
	"github.com/theduardomaciel/alloquium/internal/repository"
)

var ErrInvalidCredentials = errors.New("invalid credentials")
var ErrRefreshReuse = errors.New("refresh token reuse detected")

const refreshTokenLength = 48

type AuthService struct {
	repo         *repository.PostgresRepository
	jwtManager   *auth.JWTManager
	oauthClient  *auth.OAuthClient
	refreshTTL   time.Duration
	refreshGrace time.Duration
}

func NewAuthService(repo *repository.PostgresRepository, jwtManager *auth.JWTManager, oauthClient *auth.OAuthClient, refreshTTL, refreshGrace time.Duration) *AuthService {
	return &AuthService{repo: repo, jwtManager: jwtManager, oauthClient: oauthClient, refreshTTL: refreshTTL, refreshGrace: refreshGrace}
}

type AuthTokens struct {
	AccessToken  string
	AccessExpiry time.Time
	RefreshToken string
}

func (s *AuthService) Register(ctx context.Context, name, username, email, password string, userAgent string, ipAddress string) (domain.User, AuthTokens, error) {
	passwordHash, err := auth.HashPassword(password)
	if err != nil {
		return domain.User{}, AuthTokens{}, err
	}
	user, err := s.repo.CreateUser(ctx, name, username, email, passwordHash)
	if err != nil {
		return domain.User{}, AuthTokens{}, err
	}
	tokens, err := s.issueTokens(ctx, user.ID, userAgent, ipAddress)
	if err != nil {
		return domain.User{}, AuthTokens{}, err
	}
	return user, tokens, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string, userAgent string, ipAddress string) (domain.User, AuthTokens, error) {
	user, passwordHash, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		return domain.User{}, AuthTokens{}, err
	}
	if err := auth.ComparePassword(passwordHash, password); err != nil {
		return domain.User{}, AuthTokens{}, ErrInvalidCredentials
	}
	tokens, err := s.issueTokens(ctx, user.ID, userAgent, ipAddress)
	if err != nil {
		return domain.User{}, AuthTokens{}, err
	}
	return user, tokens, nil
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken string, userAgent, ipAddress string) (AuthTokens, error) {
	refreshHash := hashToken(refreshToken)
	session, err := s.repo.GetSessionByRefreshHash(ctx, refreshHash)
	if err != nil {
		return AuthTokens{}, err
	}
	if session.RevokedAt != nil {
		return AuthTokens{}, ErrInvalidCredentials
	}
	if time.Now().After(session.ExpiresAt) {
		return AuthTokens{}, ErrInvalidCredentials
	}
	if session.ReplacedBy != nil {
		if session.ReplacedAt != nil && time.Since(*session.ReplacedAt) <= s.refreshGrace {
			return s.issueTokensWithRotation(ctx, session.UserID, session.ID, userAgent, ipAddress)
		}
		_ = s.repo.RevokeAllSessions(ctx, session.UserID)
		return AuthTokens{}, ErrRefreshReuse
	}
	return s.issueTokensWithRotation(ctx, session.UserID, session.ID, userAgent, ipAddress)
}

func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	refreshHash := hashToken(refreshToken)
	session, err := s.repo.GetSessionByRefreshHash(ctx, refreshHash)
	if err != nil {
		return err
	}
	return s.repo.RevokeSession(ctx, session.ID)
}

func (s *AuthService) OAuthAuthURL(provider auth.OAuthProvider, state string) (string, error) {
	return s.oauthClient.AuthCodeURL(provider, state)
}

func (s *AuthService) OAuthCallback(ctx context.Context, provider auth.OAuthProvider, code string, userAgent, ipAddress string) (domain.User, AuthTokens, error) {
	token, err := s.oauthClient.Exchange(ctx, provider, code)
	if err != nil {
		return domain.User{}, AuthTokens{}, err
	}
	oauthUser, err := s.oauthClient.FetchUser(ctx, provider, token)
	if err != nil {
		return domain.User{}, AuthTokens{}, err
	}
	if oauthUser.Email == "" {
		oauthUser.Email = fmt.Sprintf("%s_%s@oauth.local", provider, oauthUser.ProviderUserID)
	}
	user, err := s.repo.GetUserByOAuth(ctx, string(provider), oauthUser.ProviderUserID)
	if err != nil {
		user = domain.User{
			Name:     oauthUser.Name,
			Username: buildUsername(oauthUser),
			Email:    oauthUser.Email,
			ImageURL: oauthUser.AvatarURL,
		}
		passwordHash, hashErr := auth.HashPassword(randomString(12))
		if hashErr != nil {
			return domain.User{}, AuthTokens{}, hashErr
		}
		user, err = s.repo.CreateUser(ctx, user.Name, user.Username, user.Email, passwordHash)
		if err != nil {
			return domain.User{}, AuthTokens{}, err
		}
		identity := domain.UserOAuthIdentity{
			Provider:       string(provider),
			ProviderUserID: oauthUser.ProviderUserID,
			Email:          oauthUser.Email,
			Name:           oauthUser.Name,
			AvatarURL:      oauthUser.AvatarURL,
		}
		if err := s.repo.CreateOAuthIdentity(ctx, user.ID, identity); err != nil {
			return domain.User{}, AuthTokens{}, err
		}
	}
	tokens, err := s.issueTokens(ctx, user.ID, userAgent, ipAddress)
	if err != nil {
		return domain.User{}, AuthTokens{}, err
	}
	return user, tokens, nil
}

func (s *AuthService) issueTokens(ctx context.Context, userID, userAgent, ipAddress string) (AuthTokens, error) {
	accessToken, accessExpiry, err := s.jwtManager.Generate(userID)
	if err != nil {
		return AuthTokens{}, err
	}
	refreshToken := randomString(refreshTokenLength)
	refreshHash := hashToken(refreshToken)
	_, err = s.repo.CreateSession(ctx, userID, refreshHash, userAgent, ipAddress, time.Now().Add(s.refreshTTL))
	if err != nil {
		return AuthTokens{}, err
	}
	return AuthTokens{AccessToken: accessToken, AccessExpiry: accessExpiry, RefreshToken: refreshToken}, nil
}

func (s *AuthService) issueTokensWithRotation(ctx context.Context, userID, sessionID, userAgent, ipAddress string) (AuthTokens, error) {
	accessToken, accessExpiry, err := s.jwtManager.Generate(userID)
	if err != nil {
		return AuthTokens{}, err
	}
	refreshToken := randomString(refreshTokenLength)
	refreshHash := hashToken(refreshToken)
	_, err = s.repo.RotateSession(ctx, sessionID, refreshHash, time.Now().Add(s.refreshTTL))
	if err != nil {
		return AuthTokens{}, err
	}
	return AuthTokens{AccessToken: accessToken, AccessExpiry: accessExpiry, RefreshToken: refreshToken}, nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func randomString(length int) string {
	buf := make([]byte, length)
	_, _ = rand.Read(buf)
	return base64.RawURLEncoding.EncodeToString(buf)
}

func buildUsername(user *auth.OAuthUser) string {
	base := user.Name
	if base == "" {
		base = "user"
	}
	return strings.ToLower(strings.ReplaceAll(base, " ", "")) + randomString(4)
}
