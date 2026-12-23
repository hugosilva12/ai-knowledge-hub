package postgres

import (
	"context"
	"errors"
	"time"

	"ai-knowledge-hub/internal/auth"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (s *Store) CreateUser(ctx context.Context, username, passwordHash string) (auth.User, error) {
	var user auth.User
	err := s.pool.QueryRow(ctx, `INSERT INTO users (username, password_hash) VALUES ($1, $2) RETURNING id, username, password_hash`, username, passwordHash).Scan(&user.ID, &user.Username, &user.PasswordHash)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return auth.User{}, auth.ErrUsernameTaken
	}
	return user, err
}

func (s *Store) FindUser(ctx context.Context, username string) (auth.User, error) {
	var user auth.User
	err := s.pool.QueryRow(ctx, `SELECT id, username, password_hash FROM users WHERE username = $1`, username).Scan(&user.ID, &user.Username, &user.PasswordHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.User{}, auth.ErrNotFound
	}
	return user, err
}

func (s *Store) CreateSession(ctx context.Context, id string, userID int64, expires time.Time) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO auth_sessions (id, user_id, expires_at) VALUES ($1, $2, $3)`, id, userID, expires)
	return err
}

func (s *Store) SessionUser(ctx context.Context, id string, userID int64) (auth.User, error) {
	var user auth.User
	err := s.pool.QueryRow(ctx, `SELECT u.id, u.username FROM auth_sessions s JOIN users u ON u.id = s.user_id WHERE s.id = $1 AND s.user_id = $2 AND s.revoked_at IS NULL AND s.expires_at > NOW()`, id, userID).Scan(&user.ID, &user.Username)
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.User{}, auth.ErrNotFound
	}
	return user, err
}

func (s *Store) RevokeSession(ctx context.Context, id string, userID int64) error {
	_, err := s.pool.Exec(ctx, `UPDATE auth_sessions SET revoked_at = NOW() WHERE id = $1 AND user_id = $2`, id, userID)
	return err
}
