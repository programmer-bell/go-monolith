package image

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/google/uuid"
	"github.com/programmer-bell/go-monolith/internal/auth"
	"github.com/programmer-bell/go-monolith/internal/httpx"
)

const (
	maxImageBytes = 5 << 20
	maxImageCount = 10
)

type Handler struct {
	db      *sql.DB
	storage Storage
}

func NewHandler(db *sql.DB, storage Storage) *Handler {
	return &Handler{db: db, storage: storage}
}

type uploadResponse struct {
	ID          string `json:"id"`
	StorageKey  string `json:"storage_key"`
	ContentType string `json:"content_type"`
	SizeBytes   int64  `json:"size_bytes"`
	Position    int    `json:"position"`
}

func (h *Handler) Upload(w http.ResponseWriter, r *http.Request) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "authentication required", httpx.CodeUnauthenticated)
		return
	}
	listingID := r.PathValue("id")
	if _, err := uuid.Parse(listingID); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid id", httpx.CodeInvalidID)
		return
	}

	var ownerID string
	err := h.db.QueryRowContext(r.Context(), `SELECT owner_id::text FROM listing WHERE id=$1 AND deleted_at IS NULL`, listingID).Scan(&ownerID)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.Error(w, http.StatusNotFound, "listing not found", httpx.CodeNotFound)
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
		return
	}
	if ownerID != u.ID && !u.IsAdmin {
		httpx.Error(w, http.StatusForbidden, "you cannot add images to this listing", httpx.CodeForbidden)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxImageBytes+1<<20)
	if err := r.ParseMultipartForm(maxImageBytes + 1<<20); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid multipart body", httpx.CodeMalformedJson)
		return
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		httpx.Error(w, http.StatusUnprocessableEntity, "file is required", httpx.CodeValidationFailed)
		return
	}
	defer file.Close()

	limited := io.LimitReader(file, maxImageBytes+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
		return
	}
	if len(data) == 0 || int64(len(data)) > maxImageBytes {
		httpx.Error(w, http.StatusRequestEntityTooLarge, "image exceeds 5 MB", httpx.CodeBodyTooLarge)
		return
	}
	contentType := http.DetectContentType(data)
	if contentType != "image/jpeg" && contentType != "image/png" && contentType != "image/webp" {
		httpx.Error(w, http.StatusUnprocessableEntity, "unsupported image content", httpx.CodeValidationFailed)
		return
	}

	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
		return
	}
	defer tx.Rollback()

	var count, position int
	if err := tx.QueryRowContext(r.Context(), `SELECT COUNT(*), COALESCE(MAX(position)+1,0) FROM listing_images WHERE listing_id=$1`, listingID).Scan(&count, &position); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
		return
	}
	if count >= maxImageCount {
		httpx.Error(w, http.StatusUnprocessableEntity, "listing already has 10 images", httpx.CodeConflict)
		return
	}

	key := fmt.Sprintf("%s_%s%s", listingID, uuid.NewString(), extensionForContentType(contentType))
	imageID, err := insertImage(r.Context(), tx, listingID, key, position, contentType, int64(len(data)))
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
		return
	}
	if err := h.storage.Save(r.Context(), key, bytes.NewReader(data)); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to store image", httpx.CodeInternalError)
		return
	}
	if err := tx.Commit(); err != nil {
		_ = h.storage.Delete(context.Background(), key)
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
		return
	}

	writeUploadJSON(w, http.StatusCreated, uploadResponse{
		ID: imageID, StorageKey: key, ContentType: contentType,
		SizeBytes: int64(len(data)), Position: position,
	})
}

func insertImage(ctx context.Context, tx *sql.Tx, listingID, key string, position int, contentType string, size int64) (string, error) {
	var id string
	err := tx.QueryRowContext(ctx, `
		INSERT INTO listing_images (listing_id, storage_key, position, content_type, size_bytes)
		VALUES ($1,$2,$3,$4,$5) RETURNING id::text`,
		listingID, key, position, contentType, size).Scan(&id)
	return id, err
}

func extensionForContentType(contentType string) string {
	switch contentType {
	case "image/png":
		return ".png"
	case "image/webp":
		return ".webp"
	default:
		return ".jpg"
	}
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "authentication required", httpx.CodeUnauthenticated)
		return
	}
	listingID := r.PathValue("id")
	imageID := r.PathValue("imageID")
	if _, err := uuid.Parse(listingID); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid id", httpx.CodeInvalidID)
		return
	}
	if _, err := uuid.Parse(imageID); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid id", httpx.CodeInvalidID)
		return
	}

	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
		return
	}
	defer tx.Rollback()
	var ownerID, storageKey string
	err = tx.QueryRowContext(r.Context(), `
		SELECT l.owner_id::text, i.storage_key
		FROM listing_images i JOIN listing l ON l.id=i.listing_id
		WHERE i.id=$1 AND i.listing_id=$2 AND l.deleted_at IS NULL`, imageID, listingID).Scan(&ownerID, &storageKey)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.Error(w, http.StatusNotFound, "image not found", httpx.CodeNotFound)
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
		return
	}
	if ownerID != u.ID && !u.IsAdmin {
		httpx.Error(w, http.StatusForbidden, "you cannot delete this image", httpx.CodeForbidden)
		return
	}
	if _, err := tx.ExecContext(r.Context(), `DELETE FROM listing_images WHERE id=$1`, imageID); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
		return
	}
	if err := tx.Commit(); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
		return
	}
	if err := h.storage.Delete(context.Background(), storageKey); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "image row deleted but storage cleanup failed", httpx.CodeInternalError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeUploadJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
