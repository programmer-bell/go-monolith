package listing

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

type Repository interface {
	Create(ctx context.Context, r CreateRequest, ownerID string) (Listing, error)
	List(ctx context.Context) ([]Listing, error)
	Browse(ctx context.Context, filter BrowseFilter) ([]Listing, string, error)
	Get(ctx context.Context, id string) (Listing, error)
	Patch(ctx context.Context, id string, r PatchRequest) (Listing, error)
	SoftDelete(ctx context.Context, id string) error
	UpdateStatus(ctx context.Context, id, status string) (Listing, error)
	ListByOwner(ctx context.Context, ownerID string) ([]Listing, error)
}

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Create(ctx context.Context, req CreateRequest, ownerID string) (Listing, error) {
	var out Listing
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO listing (title, description, price, city, owner_id)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id::text, title, description, price, city, status, version, created_at, updated_at`,
		stringsTrim(req.Title), stringsTrim(req.Description), req.Price, stringsTrim(req.City), ownerID,
	).Scan(&out.ID, &out.Title, &out.Description, &out.Price, &out.City, &out.Status, &out.Version, &out.CreatedAt, &out.UpdatedAt)
	return out, err
}

func stringsTrim(v string) string {
	return strings.TrimSpace(v)
}

func (r *PostgresRepository) List(ctx context.Context) ([]Listing, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id::text, title, description, price, city, status, version, created_at, updated_at
		FROM listing
		WHERE deleted_at IS NULL
		ORDER BY created_at DESC, id DESC
		LIMIT 100`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]Listing, 0)
	for rows.Next() {
		var l Listing
		if err := rows.Scan(&l.ID, &l.Title, &l.Description, &l.Price, &l.City, &l.Status, &l.Version, &l.CreatedAt, &l.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, l)
	}
	return items, rows.Err()
}

func (r *PostgresRepository) Get(ctx context.Context, id string) (Listing, error) {
	var l Listing
	err := r.db.QueryRowContext(ctx, `
		SELECT id::text, title, description, price, city, status, version, created_at, updated_at, owner_id::text
		FROM listing
		WHERE id = $1 AND deleted_at IS NULL`, id,
	).Scan(&l.ID, &l.Title, &l.Description, &l.Price, &l.City, &l.Status, &l.Version, &l.CreatedAt, &l.UpdatedAt, &l.OwnerID)
	if errors.Is(err, sql.ErrNoRows) {
		return Listing{}, ErrNotFound
	}
	return l, err
}

func (r *PostgresRepository) Patch(ctx context.Context, id string, req PatchRequest) (Listing, error) {
	current, err := r.Get(ctx, id)
	if err != nil {
		return Listing{}, err
	}
	title, description, city, price := current.Title, current.Description, current.City, current.Price
	if req.Title != nil {
		title = stringsTrim(*req.Title)
	}
	if req.Description != nil {
		description = stringsTrim(*req.Description)
	}
	if req.City != nil {
		city = stringsTrim(*req.City)
	}
	if req.Price != nil {
		price = *req.Price
	}

	var out Listing
	err = r.db.QueryRowContext(ctx, `
		UPDATE listing
		SET title=$1, description=$2, price=$3, city=$4, version=version+1, updated_at=NOW()
		WHERE id=$5 AND version=$6 AND deleted_at IS NULL
		RETURNING id::text, title, description, price, city, status, version, created_at, updated_at`,
		title, description, price, city, id, req.Version,
	).Scan(&out.ID, &out.Title, &out.Description, &out.Price, &out.City, &out.Status, &out.Version, &out.CreatedAt, &out.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Listing{}, ErrConflict
	}
	return out, err
}

func (r *PostgresRepository) SoftDelete(ctx context.Context, id string) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE listing SET deleted_at=NOW(), updated_at=NOW()
		WHERE id=$1 AND deleted_at IS NULL`, id)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) Browse(ctx context.Context, filter BrowseFilter) ([]Listing, string, error) {
	where := []string{"deleted_at IS NULL", "status='active'"}
	args := make([]any, 0)
	add := func(condition string, value any) {
		args = append(args, value)
		where = append(where, fmt.Sprintf(condition, len(args)))
	}
	if filter.Query != "" {
		args = append(args, filter.Query)
		where = append(where, fmt.Sprintf("(title ILIKE '%%' || $%d || '%%' OR description ILIKE '%%' || $%d || '%%')", len(args), len(args)))
	}
	if filter.City != "" {
		add("city=$%d", filter.City)
	}
	if filter.MinPrice > 0 {
		add("price>= $%d", filter.MinPrice)
	}
	if filter.MaxPrice > 0 {
		add("price<= $%d", filter.MaxPrice)
	}
	if filter.Category != "" {
		add("category_id=(SELECT id FROM categories WHERE slug=$%d)", filter.Category)
	}
	order := "created_at DESC, id DESC"
	switch filter.Sort {
	case "price_asc":
		order = "price ASC, created_at DESC, id DESC"
	case "price_desc":
		order = "price DESC, created_at DESC, id DESC"
	}
	query := "SELECT id::text, title, description, price, city, status, version, created_at, updated_at FROM listing WHERE " + strings.Join(where, " AND ") + " ORDER BY " + order + " LIMIT $" + fmt.Sprint(len(args)+1)
	args = append(args, filter.Limit+1)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	items := make([]Listing, 0)
	for rows.Next() {
		var l Listing
		if err := rows.Scan(&l.ID, &l.Title, &l.Description, &l.Price, &l.City, &l.Status, &l.Version, &l.CreatedAt, &l.UpdatedAt); err != nil {
			return nil, "", err
		}
		items = append(items, l)
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
	}
	next := ""
	if len(items) > filter.Limit {
		items = items[:filter.Limit]
		last := items[len(items)-1]
		next = last.CreatedAt.Format("20060102T150405.000000000Z07:00") + "|" + last.ID
	}
	return items, next, nil
}

func (r *PostgresRepository) UpdateStatus(ctx context.Context, id, status string) (Listing, error) {
	var l Listing
	err := r.db.QueryRowContext(ctx, `
		UPDATE listing
		SET status=$1, version=version+1, updated_at=NOW()
		WHERE id=$2 AND deleted_at IS NULL
		RETURNING id::text, title, description, price, city, status, version, created_at, updated_at`,
		status, id,
	).Scan(&l.ID, &l.Title, &l.Description, &l.Price, &l.City, &l.Status, &l.Version, &l.CreatedAt, &l.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Listing{}, ErrNotFound
	}
	return l, err
}

func (r *PostgresRepository) ListByOwner(ctx context.Context, ownerID string) ([]Listing, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id::text, title, description, price, city, status, version, created_at, updated_at
		FROM listing
		WHERE owner_id=$1 AND deleted_at IS NULL
		ORDER BY created_at DESC, id DESC`, ownerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Listing, 0)
	for rows.Next() {
		var l Listing
		if err := rows.Scan(&l.ID, &l.Title, &l.Description, &l.Price, &l.City, &l.Status, &l.Version, &l.CreatedAt, &l.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, l)
	}
	return items, rows.Err()
}
