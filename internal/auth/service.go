package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type Service struct{ repo Repository }

func NewService(repo Repository) *Service { return &Service{repo: repo} }

func (s *Service) Register(ctx context.Context, req RegisterRequest) (User, string, error) {
	email := strings.TrimSpace(strings.ToLower(req.Email))
	name := strings.TrimSpace(req.Name)
	if email == "" || !strings.Contains(email, "@") {
		return User{}, "", errors.New("invalid email")
	}
	if len(req.Password) < 8 || len(req.Password) > 72 {
		return User{}, "", errors.New("password must be between 8 and 72 characters")
	}
	if name == "" {
		return User{}, "", errors.New("name must not be empty")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, "", err
	}
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return User{}, "", err
	}
	verificationToken := hex.EncodeToString(tokenBytes)
	verificationHash := hashToken(verificationToken)
	u, err := s.repo.CreateUser(ctx, email, string(hash), name, verificationHash)
	return u, verificationToken, err
}

func (s *Service) Login(ctx context.Context, req LoginRequest) (User, string, error) {
	u, passwordHash, err := s.repo.GetByEmail(ctx, strings.TrimSpace(req.Email))
	if err != nil {
		return User{}, "", ErrInvalidCredentials
	}
	if bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password)) != nil {
		return User{}, "", ErrInvalidCredentials
	}
	if !u.EmailVerified {
		return User{}, "", ErrEmailNotVerified
	}
	token, err := s.repo.CreateSession(ctx, u.ID, 24*time.Hour)
	return u, token, err
}

func (s *Service) Logout(ctx context.Context, token string) error {
	return s.repo.DeleteSession(ctx, token)
}

func (s *Service) VerifyEmail(ctx context.Context, token string) error {
	return s.repo.VerifyEmail(ctx, hashToken(token))
}
