package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/theduardomaciel/alloquium/internal/domain"
)

var ErrUserNotFound = errors.New("user not found")
var ErrSessionNotFound = errors.New("session not found")

func (r *PostgresRepository) CreateUser(ctx context.Context, name, username, email, passwordHash string) (domain.User, error) {
	userID := uuid.NewString()
	_, err := r.DB.ExecContext(ctx, `
		INSERT INTO users (id, name, username, email, created_at)
		VALUES ($1, $2, $3, $4, NOW())
	`, userID, name, username, email)
	if err != nil {
		return domain.User{}, err
	}
	_, err = r.DB.ExecContext(ctx, `
		INSERT INTO user_credentials (user_id, password_hash, created_at)
		VALUES ($1, $2, NOW())
	`, userID, passwordHash)
	if err != nil {
		return domain.User{}, err
	}
	return domain.User{ID: userID, Name: name, Username: username, Email: email, CreatedAt: time.Now()}, nil
}

func (r *PostgresRepository) GetUserByEmail(ctx context.Context, email string) (domain.User, string, error) {
	row := r.DB.QueryRowContext(ctx, `
		SELECT u.id, u.name, u.username, u.email, u.image_url, u.created_at, c.password_hash
		FROM users u
		JOIN user_credentials c ON c.user_id = u.id
		WHERE u.email = $1
	`, email)
	var user domain.User
	var passwordHash string
	if err := row.Scan(&user.ID, &user.Name, &user.Username, &user.Email, &user.ImageURL, &user.CreatedAt, &passwordHash); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.User{}, "", ErrUserNotFound
		}
		return domain.User{}, "", err
	}
	return user, passwordHash, nil
}

func (r *PostgresRepository) GetUserByID(ctx context.Context, id string) (domain.User, error) {
	row := r.DB.QueryRowContext(ctx, `
		SELECT id, name, username, email, image_url, created_at
		FROM users
		WHERE id = $1
	`, id)
	var user domain.User
	if err := row.Scan(&user.ID, &user.Name, &user.Username, &user.Email, &user.ImageURL, &user.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.User{}, ErrUserNotFound
		}
		return domain.User{}, err
	}
	return user, nil
}

func (r *PostgresRepository) CreateOAuthIdentity(ctx context.Context, userID string, identity domain.UserOAuthIdentity) error {
	_, err := r.DB.ExecContext(ctx, `
		INSERT INTO user_oauth_identities (id, user_id, provider, provider_user_id, email, name, avatar_url, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
	`, uuid.NewString(), userID, identity.Provider, identity.ProviderUserID, identity.Email, identity.Name, identity.AvatarURL)
	return err
}

func (r *PostgresRepository) GetUserByOAuth(ctx context.Context, provider string, providerUserID string) (domain.User, error) {
	row := r.DB.QueryRowContext(ctx, `
		SELECT u.id, u.name, u.username, u.email, u.image_url, u.created_at
		FROM users u
		JOIN user_oauth_identities o ON o.user_id = u.id
		WHERE o.provider = $1 AND o.provider_user_id = $2
	`, provider, providerUserID)
	var user domain.User
	if err := row.Scan(&user.ID, &user.Name, &user.Username, &user.Email, &user.ImageURL, &user.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.User{}, ErrUserNotFound
		}
		return domain.User{}, err
	}
	return user, nil
}

func (r *PostgresRepository) CreateSession(ctx context.Context, userID, refreshTokenHash, userAgent, ipAddress string, expiresAt time.Time) (domain.UserSession, error) {
	sessionID := uuid.NewString()
	_, err := r.DB.ExecContext(ctx, `
		INSERT INTO user_sessions (id, user_id, refresh_token_hash, expires_at, created_at, user_agent, ip_address)
		VALUES ($1, $2, $3, $4, NOW(), $5, $6)
	`, sessionID, userID, refreshTokenHash, expiresAt, userAgent, ipAddress)
	if err != nil {
		return domain.UserSession{}, err
	}
	return domain.UserSession{ID: sessionID, UserID: userID, RefreshTokenHash: refreshTokenHash, ExpiresAt: expiresAt, CreatedAt: time.Now(), UserAgent: userAgent, IPAddress: ipAddress}, nil
}

func (r *PostgresRepository) GetSessionByRefreshHash(ctx context.Context, refreshHash string) (domain.UserSession, error) {
	row := r.DB.QueryRowContext(ctx, `
		SELECT id, user_id, refresh_token_hash, replaced_by, replaced_at, revoked_at, expires_at, created_at, user_agent, ip_address
		FROM user_sessions
		WHERE refresh_token_hash = $1
	`, refreshHash)
	var session domain.UserSession
	if err := row.Scan(&session.ID, &session.UserID, &session.RefreshTokenHash, &session.ReplacedBy, &session.ReplacedAt, &session.RevokedAt, &session.ExpiresAt, &session.CreatedAt, &session.UserAgent, &session.IPAddress); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.UserSession{}, ErrSessionNotFound
		}
		return domain.UserSession{}, err
	}
	return session, nil
}

func (r *PostgresRepository) RotateSession(ctx context.Context, oldSessionID, newRefreshHash string, expiresAt time.Time) (domain.UserSession, error) {
	newID := uuid.NewString()
	_, err := r.DB.ExecContext(ctx, `
		INSERT INTO user_sessions (id, user_id, refresh_token_hash, expires_at, created_at, user_agent, ip_address)
		SELECT $1, user_id, $2, $3, NOW(), user_agent, ip_address
		FROM user_sessions
		WHERE id = $4
	`, newID, newRefreshHash, expiresAt, oldSessionID)
	if err != nil {
		return domain.UserSession{}, err
	}
	_, err = r.DB.ExecContext(ctx, `
		UPDATE user_sessions
		SET replaced_by = $1, replaced_at = NOW()
		WHERE id = $2
	`, newID, oldSessionID)
	if err != nil {
		return domain.UserSession{}, err
	}
	return domain.UserSession{ID: newID, RefreshTokenHash: newRefreshHash, ExpiresAt: expiresAt}, nil
}

func (r *PostgresRepository) RevokeSession(ctx context.Context, sessionID string) error {
	_, err := r.DB.ExecContext(ctx, `
		UPDATE user_sessions SET revoked_at = NOW() WHERE id = $1
	`, sessionID)
	return err
}

func (r *PostgresRepository) RevokeAllSessions(ctx context.Context, userID string) error {
	_, err := r.DB.ExecContext(ctx, `
		UPDATE user_sessions SET revoked_at = NOW() WHERE user_id = $1
	`, userID)
	return err
}
