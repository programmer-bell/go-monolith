package favorite

import (
	"database/sql"
	"encoding/json"
	"github.com/google/uuid"
	"github.com/programmer-bell/go-monolith/internal/auth"
	"github.com/programmer-bell/go-monolith/internal/httpx"
	"net/http"
)

type Handler struct{ db *sql.DB }

func NewHandler(db *sql.DB) *Handler { return &Handler{db: db} }

func (h *Handler) Put(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid id", httpx.CodeInvalidID)
		return
	}
	_, err := h.db.ExecContext(r.Context(), `
		INSERT INTO favorites (user_id, listing_id)
		SELECT $1, id FROM listing WHERE id=$2 AND deleted_at IS NULL
		ON CONFLICT DO NOTHING`, u.ID, id)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid id", httpx.CodeInvalidID)
		return
	}
	_, err := h.db.ExecContext(r.Context(), `DELETE FROM favorites WHERE user_id=$1 AND listing_id=$2`, u.ID, id)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	rows, err := h.db.QueryContext(r.Context(), `
		SELECT l.id::text, l.title, l.description, l.price, l.city, l.status, l.version, l.created_at, l.updated_at
		FROM favorites f JOIN listing l ON l.id=f.listing_id
		WHERE f.user_id=$1 AND l.deleted_at IS NULL
		ORDER BY f.created_at DESC`, u.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
		return
	}
	defer rows.Close()
	items := make([]map[string]any, 0)
	for rows.Next() {
		var id, title, description, city, status string
		var price, version int64
		var createdAt, updatedAt interface{}
		if err := rows.Scan(&id, &title, &description, &price, &city, &status, &version, &createdAt, &updatedAt); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
			return
		}
		items = append(items, map[string]any{"id": id, "title": title, "description": description, "price": price, "city": city, "status": status, "version": version})
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"items": items, "next_cursor": ""})
}
