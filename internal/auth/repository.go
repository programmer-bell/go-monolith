package auth

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

var ErrConflict = errors.New("email already registered")
var ErrInvalidCredentials = errors.New("invalid credentials")
var ErrSessionNotFound = errors.New("session not found")
var ErrEmailNotVerified = errors.New("email not verified")

type Repository interface {
	CreateUser(ctx context.Context, email, passwordHash, name, verificationHash string) (User, error)
	GetByEmail(ctx context.Context, email string) (User, string, error)
	GetByID(ctx context.Context, id string) (User, error)
	VerifyEmail(ctx context.Context, tokenHash string) error
	CreateSession(ctx context.Context, userID string, ttl time.Duration) (string, error)
	DeleteSession(ctx context.Context, token string) error
	UserByToken(ctx context.Context, token string) (User, error)
}

type PostgresRepository struct{ db *sql.DB }

func NewPostgresRepository(db *sql.DB) *PostgresRepository { return &PostgresRepository{db: db} }

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (r *PostgresRepository) CreateUser(ctx context.Context, email, passwordHash, name, verificationHash string) (User, error) {
	var u User
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO users (email, email_normalized, password_hash, name, verification_token_hash)
		VALUES ($1, lower($1), $2, $3, $4)
		RETURNING id::text, email, name, email_verified, is_admin, created_at`,
		email, passwordHash, name, verificationHash,
	).Scan(&u.ID, &u.Email, &u.Name, &u.EmailVerified, &u.IsAdmin, &u.CreatedAt)
	if err != nil {
		var pgErr interface{ SQLState() string }
		if errors.As(err, &pgErr) && pgErr.SQLState() == "23505" {
			return User{}, ErrConflict
		}
		return User{}, err
	}
	return u, nil
}

func (r *PostgresRepository) GetByEmail(ctx context.Context, email string) (User, string, error) {
	var u User
	var hash string
	err := r.db.QueryRowContext(ctx, `
		SELECT id::text, email, password_hash, name, email_verified, is_admin, created_at
		FROM users WHERE email_normalized=lower($1)`, email,
	).Scan(&u.ID, &u.Email, &hash, &u.Name, &u.EmailVerified, &u.IsAdmin, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, "", ErrInvalidCredentials
	}
	return u, hash, err
}

func (r *PostgresRepository) GetByID(ctx context.Context, id string) (User, error) {
	var u User
	err := r.db.QueryRowContext(ctx, `
		SELECT id::text, email, name, email_verified, is_admin, created_at
		FROM users WHERE id=$1`, id,
	).Scan(&u.ID, &u.Email, &u.Name, &u.EmailVerified, &u.IsAdmin, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrSessionNotFound
	}
	return u, err
}

func (r *PostgresRepository) VerifyEmail(ctx context.Context, tokenHash string) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE users SET email_verified=TRUE, verification_token_hash=NULL
		WHERE verification_token_hash=$1`, tokenHash)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrInvalidCredentials
	}
	return nil
}

func (r *PostgresRepository) CreateSession(ctx context.Context, userID string, ttl time.Duration) (string, error) {
	token := uuid.NewString()
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO sessions (token_hash, user_id, expires_at)
		VALUES ($1, $2, NOW()+$3::interval)`,
		hashToken(token), userID, fmt.Sprintf("%d seconds", int(ttl.Seconds())))
	return token, err
}

func (r *PostgresRepository) DeleteSession(ctx context.Context, token string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM sessions WHERE token_hash=$1`, hashToken(token))
	return err
}

func (r *PostgresRepository) UserByToken(ctx context.Context, token string) (User, error) {
	var u User
	err := r.db.QueryRowContext(ctx, `
		SELECT u.id::text, u.email, u.name, u.email_verified, u.is_admin, u.created_at
		FROM sessions s JOIN users u ON u.id=s.user_id
		WHERE s.token_hash=$1 AND s.expires_at>NOW()`, hashToken(token),
	).Scan(&u.ID, &u.Email, &u.Name, &u.EmailVerified, &u.IsAdmin, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrSessionNotFound
	}
	return u, err
}
