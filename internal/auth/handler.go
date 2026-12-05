package auth

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/programmer-bell/go-monolith/internal/httpx"
)

type Handler struct {
	service *Service
	repo    Repository
	logger  *slog.Logger
}

func NewHandler(service *Service, repo Repository, logger *slog.Logger) *Handler {
	return &Handler{service: service, repo: repo, logger: logger}
}

func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(dst); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid body", httpx.CodeMalformedJson)
		return false
	}
	if err := d.Decode(&struct{}{}); err != io.EOF {
		httpx.Error(w, http.StatusBadRequest, "invalid body", httpx.CodeMalformedJson)
		return false
	}
	return true
}

func writeAuthJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if !decode(w, r, &req) {
		return
	}
	u, verificationToken, err := h.service.Register(r.Context(), req)
	if errors.Is(err, ErrConflict) {
		httpx.Error(w, http.StatusConflict, "email already registered", httpx.CodeConflict)
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusUnprocessableEntity, err.Error(), httpx.CodeValidationFailed)
		return
	}
	writeAuthJSON(w, http.StatusCreated, map[string]any{
		"user":               u,
		"verification_token": verificationToken,
	})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if !decode(w, r, &req) {
		return
	}
	u, token, err := h.service.Login(r.Context(), req)
	if errors.Is(err, ErrEmailNotVerified) {
		httpx.Error(w, http.StatusForbidden, "email is not verified", httpx.CodeForbidden)
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusUnauthorized, "invalid email or password", httpx.CodeUnauthenticated)
		return
	}
	writeAuthJSON(w, http.StatusOK, map[string]any{"token": token, "user": u})
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	token := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
	if err := h.service.Logout(r.Context(), token); err != nil {
		h.logger.Error("logout failed", "err", err)
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	u, ok := UserFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "authentication required", httpx.CodeUnauthenticated)
		return
	}
	writeAuthJSON(w, http.StatusOK, u)
}

func (h *Handler) VerifyEmail(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Token string `json:"token"`
	}
	if !decode(w, r, &req) {
		return
	}
	if err := h.service.VerifyEmail(r.Context(), strings.TrimSpace(req.Token)); err != nil {
		httpx.Error(w, http.StatusUnprocessableEntity, "invalid or expired verification token", httpx.CodeValidationFailed)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
