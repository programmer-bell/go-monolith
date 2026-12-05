package listing

import (
	"context"
	"testing"
)

type fakeRepository struct {
	listings map[string]Listing
	next     int64
}

func (r *fakeRepository) Create(ctx context.Context, req CreateRequest, ownerID string) (Listing, error) {
	r.next++
	l := Listing{ID: "00000000-0000-0000-0000-000000000001", Title: req.Title, Description: req.Description, Price: req.Price, City: req.City, Status: "active", Version: r.next}
	r.listings[l.ID] = l
	return l, nil
}
func (r *fakeRepository) List(ctx context.Context) ([]Listing, error) {
	items := make([]Listing, 0, len(r.listings))
	for _, l := range r.listings {
		items = append(items, l)
	}
	return items, nil
}

func (r *fakeRepository) Browse(ctx context.Context, filter BrowseFilter) ([]Listing, string, error) {
	items, err := r.List(ctx)
	return items, "", err
}
func (r *fakeRepository) Get(ctx context.Context, id string) (Listing, error) {
	l, ok := r.listings[id]
	if !ok {
		return Listing{}, ErrNotFound
	}
	return l, nil
}
func (r *fakeRepository) Patch(ctx context.Context, id string, req PatchRequest) (Listing, error) {
	l, ok := r.listings[id]
	if !ok {
		return Listing{}, ErrNotFound
	}
	if l.Version != req.Version {
		return Listing{}, ErrConflict
	}
	if req.Title != nil {
		l.Title = *req.Title
	}
	l.Version++
	r.listings[id] = l
	return l, nil
}
func (r *fakeRepository) SoftDelete(ctx context.Context, id string) error {
	if _, ok := r.listings[id]; !ok {
		return ErrNotFound
	}
	delete(r.listings, id)
	return nil
}

func (r *fakeRepository) UpdateStatus(ctx context.Context, id, status string) (Listing, error) {
	l, ok := r.listings[id]
	if !ok {
		return Listing{}, ErrNotFound
	}
	l.Status = status
	r.listings[id] = l
	return l, nil
}

func (r *fakeRepository) ListByOwner(ctx context.Context, ownerID string) ([]Listing, error) {
	items := make([]Listing, 0)
	for _, l := range r.listings {
		if l.OwnerID != nil && *l.OwnerID == ownerID {
			items = append(items, l)
		}
	}
	return items, nil
}

func TestServicePatchConflict(t *testing.T) {
	owner := "owner"
	repo := &fakeRepository{listings: map[string]Listing{
		"00000000-0000-0000-0000-000000000001": {ID: "00000000-0000-0000-0000-000000000001", Title: "Phone", Description: "A good used phone", Price: 1000, City: "Delhi", Version: 2, OwnerID: &owner},
	}, next: 2}
	service := NewService(repo)
	title := "New phone"
	_, err := service.Patch(context.Background(), "00000000-0000-0000-0000-000000000001", PatchRequest{Title: &title, Version: 1}, "owner", false)
	if err != ErrConflict {
		t.Fatalf("Patch() error = %v, want conflict", err)
	}
}

func TestAllowedStatusMoves(t *testing.T) {
	tests := []struct {
		from, to string
		allowed  bool
	}{
		{"active", "sold", true},
		{"active", "archived", true},
		{"archived", "active", true},
		{"sold", "active", false},
		{"archived", "sold", false},
	}
	for _, tt := range tests {
		if got := allowedStatusMoves[tt.from][tt.to]; got != tt.allowed {
			t.Errorf("%s -> %s = %v, want %v", tt.from, tt.to, got, tt.allowed)
		}
	}
}
