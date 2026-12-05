package chat

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/programmer-bell/go-monolith/internal/auth"
	"github.com/programmer-bell/go-monolith/internal/httpx"
)

type Handler struct{ db *sql.DB }

func NewHandler(db *sql.DB) *Handler { return &Handler{db: db} }

func (h *Handler) CreateConversation(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	listingID := r.PathValue("id")
	if _, err := uuid.Parse(listingID); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid id", httpx.CodeInvalidID)
		return
	}
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
		return
	}
	defer tx.Rollback()
	var ownerID, status string
	err = tx.QueryRowContext(r.Context(), `SELECT owner_id::text, status FROM listing WHERE id=$1 AND deleted_at IS NULL`, listingID).Scan(&ownerID, &status)
	if err == sql.ErrNoRows {
		httpx.Error(w, http.StatusNotFound, "listing not found", httpx.CodeNotFound)
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
		return
	}
	if ownerID == u.ID {
		httpx.Error(w, http.StatusUnprocessableEntity, "cannot message your own listing", httpx.CodeValidationFailed)
		return
	}
	if status != "active" {
		httpx.Error(w, http.StatusUnprocessableEntity, "listing is not active", httpx.CodeValidationFailed)
		return
	}
	var id, createdAt string
	err = tx.QueryRowContext(r.Context(), `
		INSERT INTO conversations (listing_id, buyer_id)
		VALUES ($1,$2)
		ON CONFLICT (listing_id,buyer_id) DO UPDATE SET listing_id=EXCLUDED.listing_id
		RETURNING id::text, created_at::text`, listingID, u.ID).Scan(&id, &createdAt)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
		return
	}
	if err := tx.Commit(); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
		return
	}
	writeChatJSON(w, http.StatusCreated, map[string]any{"id": id, "listing_id": listingID, "created_at": createdAt})
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	rows, err := h.db.QueryContext(r.Context(), `
		SELECT c.id::text, c.listing_id::text, c.created_at
		FROM conversations c
		JOIN listing l ON l.id=c.listing_id
		WHERE c.buyer_id=$1 OR l.owner_id=$1
		ORDER BY c.created_at DESC`, u.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
		return
	}
	defer rows.Close()
	items := make([]map[string]any, 0)
	for rows.Next() {
		var id, listingID string
		var createdAt time.Time
		if err := rows.Scan(&id, &listingID, &createdAt); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
			return
		}
		items = append(items, map[string]any{"id": id, "listing_id": listingID, "created_at": createdAt})
	}
	writeChatJSON(w, http.StatusOK, map[string]any{"items": items, "next_cursor": ""})
}

func (h *Handler) Messages(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid id", httpx.CodeInvalidID)
		return
	}
	var count int
	err := h.db.QueryRowContext(r.Context(), `
		SELECT COUNT(*) FROM conversations c JOIN listing l ON l.id=c.listing_id
		WHERE c.id=$1 AND (c.buyer_id=$2 OR l.owner_id=$2)`, id, u.ID).Scan(&count)
	if err != nil || count == 0 {
		httpx.Error(w, http.StatusNotFound, "conversation not found", httpx.CodeNotFound)
		return
	}
	rows, err := h.db.QueryContext(r.Context(), `SELECT id::text, sender_id::text, body, created_at FROM messages WHERE conversation_id=$1 ORDER BY created_at`, id)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
		return
	}
	defer rows.Close()
	items := make([]map[string]any, 0)
	for rows.Next() {
		var messageID, senderID, body string
		var createdAt time.Time
		if err := rows.Scan(&messageID, &senderID, &body, &createdAt); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
			return
		}
		items = append(items, map[string]any{"id": messageID, "sender_id": senderID, "body": body, "created_at": createdAt})
	}
	writeChatJSON(w, http.StatusOK, map[string]any{"items": items, "next_cursor": ""})
}

func (h *Handler) SendMessage(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid id", httpx.CodeInvalidID)
		return
	}
	var req struct {
		Body string `json:"body"`
	}
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(&req); err != nil || strings.TrimSpace(req.Body) == "" {
		httpx.Error(w, http.StatusUnprocessableEntity, "body must not be empty", httpx.CodeValidationFailed)
		return
	}
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
		return
	}
	defer tx.Rollback()
	var count int
	err = tx.QueryRowContext(r.Context(), `
		SELECT COUNT(*) FROM conversations c JOIN listing l ON l.id=c.listing_id
		WHERE c.id=$1 AND (c.buyer_id=$2 OR l.owner_id=$2)`, id, u.ID).Scan(&count)
	if err != nil || count == 0 {
		httpx.Error(w, http.StatusNotFound, "conversation not found", httpx.CodeNotFound)
		return
	}
	var messageID string
	err = tx.QueryRowContext(r.Context(), `
		INSERT INTO messages (conversation_id, sender_id, body)
		VALUES ($1,$2,$3) RETURNING id::text`, id, u.ID, strings.TrimSpace(req.Body)).Scan(&messageID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
		return
	}
	if err := tx.Commit(); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
		return
	}
	writeChatJSON(w, http.StatusCreated, map[string]any{"id": messageID, "body": strings.TrimSpace(req.Body)})
}

func writeChatJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
