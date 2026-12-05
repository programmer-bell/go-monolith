package listing

import (
	"context"
	"testing"
)

type fakeRepository struct {
	listings map[string]Listing
	next     int64
}

func (r *fakeRepository) Create(ctx context.Context, req CreateRequest) (Listing, error) {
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

func TestServicePatchConflict(t *testing.T) {
	repo := &fakeRepository{listings: map[string]Listing{
		"00000000-0000-0000-0000-000000000001": {ID: "00000000-0000-0000-0000-000000000001", Title: "Phone", Description: "A good used phone", Price: 1000, City: "Delhi", Version: 2},
	}, next: 2}
	service := NewService(repo)
	title := "New phone"
	_, err := service.Patch(context.Background(), "00000000-0000-0000-0000-000000000001", PatchRequest{Title: &title, Version: 1})
	if err != ErrConflict {
		t.Fatalf("Patch() error = %v, want conflict", err)
	}
}
