package listing

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/programmer-bell/go-monolith/internal/auth"
	"github.com/programmer-bell/go-monolith/internal/httpx"
)

const maxBodyBytes = 1 << 20

type Handler struct {
	service *Service
	logger  *slog.Logger
}

func NewHandler(service *Service, logger *slog.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

func (h *Handler) decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		var max *http.MaxBytesError
		if errors.As(err, &max) {
			httpx.Error(w, http.StatusRequestEntityTooLarge, "request body too large", httpx.CodeBodyTooLarge)
			return false
		}
		httpx.Error(w, http.StatusBadRequest, "invalid body", httpx.CodeMalformedJson)
		return false
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		httpx.Error(w, http.StatusBadRequest, "invalid body", httpx.CodeMalformedJson)
		return false
	}
	return true
}

func validID(id string) bool {
	_, err := uuid.Parse(id)
	return err == nil
}

func (h *Handler) handleValidation(w http.ResponseWriter, err error) {
	var verr *ValidationError
	if errors.As(err, &verr) {
		httpx.ValidationError(w, http.StatusUnprocessableEntity, verr.Message, httpx.CodeValidationFailed, verr.Field)
		return
	}
	httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "authentication required", httpx.CodeUnauthenticated)
		return
	}
	if !u.EmailVerified {
		httpx.Error(w, http.StatusForbidden, "email is not verified", httpx.CodeForbidden)
		return
	}
	var req CreateRequest
	if !h.decode(w, r, &req) {
		return
	}
	out, err := h.service.Create(r.Context(), req, u.ID)
	if err != nil {
		h.handleValidation(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, out)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	filter := BrowseFilter{
		Query:    r.URL.Query().Get("q"),
		City:     r.URL.Query().Get("city"),
		Category: r.URL.Query().Get("category"),
		Sort:     r.URL.Query().Get("sort"),
		Limit:    limit,
		Cursor:   r.URL.Query().Get("cursor"),
	}
	filter.MinPrice, _ = strconv.ParseInt(r.URL.Query().Get("min_price"), 10, 64)
	filter.MaxPrice, _ = strconv.ParseInt(r.URL.Query().Get("max_price"), 10, 64)
	items, next, err := h.service.Browse(r.Context(), filter)
	if err != nil {
		h.logger.Error("list listings failed", "err", err)
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "next_cursor": next})
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !validID(id) {
		httpx.Error(w, http.StatusBadRequest, "invalid id", httpx.CodeInvalidID)
		return
	}
	out, err := h.service.Get(r.Context(), id)
	if errors.Is(err, ErrNotFound) {
		httpx.Error(w, http.StatusNotFound, "listing not found", httpx.CodeNotFound)
		return
	}
	if errors.Is(err, ErrForbidden) {
		httpx.Error(w, http.StatusForbidden, "you cannot delete this listing", httpx.CodeForbidden)
		return
	}
	if err != nil {
		h.logger.Error("get listing failed", "err", err)
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *Handler) Patch(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !validID(id) {
		httpx.Error(w, http.StatusBadRequest, "invalid id", httpx.CodeInvalidID)
		return
	}
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "authentication required", httpx.CodeUnauthenticated)
		return
	}
	var req PatchRequest
	if !h.decode(w, r, &req) {
		return
	}
	out, err := h.service.Patch(r.Context(), id, req, u.ID, u.IsAdmin)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			httpx.Error(w, http.StatusNotFound, "listing not found", httpx.CodeNotFound)
			return
		}
		if errors.Is(err, ErrConflict) {
			httpx.Error(w, http.StatusConflict, "listing was modified", httpx.CodeConflict)
			return
		}
		if errors.Is(err, ErrForbidden) {
			httpx.Error(w, http.StatusForbidden, "you cannot modify this listing", httpx.CodeForbidden)
			return
		}
		h.handleValidation(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !validID(id) {
		httpx.Error(w, http.StatusBadRequest, "invalid id", httpx.CodeInvalidID)
		return
	}
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "authentication required", httpx.CodeUnauthenticated)
		return
	}
	err := h.service.Delete(r.Context(), id, u.ID, u.IsAdmin)
	if errors.Is(err, ErrNotFound) {
		httpx.Error(w, http.StatusNotFound, "listing not found", httpx.CodeNotFound)
		return
	}
	if err != nil {
		h.logger.Error("delete listing failed", "err", err)
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ChangeStatus(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !validID(id) {
		httpx.Error(w, http.StatusBadRequest, "invalid id", httpx.CodeInvalidID)
		return
	}
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "authentication required", httpx.CodeUnauthenticated)
		return
	}
	var req StatusRequest
	if !h.decode(w, r, &req) {
		return
	}
	out, err := h.service.ChangeStatus(r.Context(), id, req.Status, u.ID, u.IsAdmin)
	if errors.Is(err, ErrNotFound) {
		httpx.Error(w, http.StatusNotFound, "listing not found", httpx.CodeNotFound)
		return
	}
	if errors.Is(err, ErrForbidden) {
		httpx.Error(w, http.StatusForbidden, "you cannot change this listing", httpx.CodeForbidden)
		return
	}
	if errors.Is(err, ErrInvalidStatusMove) {
		httpx.Error(w, http.StatusConflict, "invalid status move", httpx.CodeConflict)
		return
	}
	if err != nil {
		h.logger.Error("change listing status failed", "err", err)
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *Handler) MyListings(w http.ResponseWriter, r *http.Request) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "authentication required", httpx.CodeUnauthenticated)
		return
	}
	items, err := h.service.MyListings(r.Context(), u.ID)
	if err != nil {
		h.logger.Error("list my listings failed", "err", err)
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "next_cursor": ""})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
