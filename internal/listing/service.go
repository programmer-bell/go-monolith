package listing

import (
	"context"
	"errors"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, req CreateRequest, ownerID string) (Listing, error) {
	if err := req.Validate(); err != nil {
		return Listing{}, err
	}
	return s.repo.Create(ctx, req, ownerID)
}

func (s *Service) List(ctx context.Context) ([]Listing, error) {
	return s.repo.List(ctx)
}

func (s *Service) Browse(ctx context.Context, filter BrowseFilter) ([]Listing, string, error) {
	if filter.Limit < 1 {
		filter.Limit = 20
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}
	switch filter.Sort {
	case "", "newest", "price_asc", "price_desc":
	default:
		filter.Sort = "newest"
	}
	return s.repo.Browse(ctx, filter)
}

func (s *Service) Get(ctx context.Context, id string) (Listing, error) {
	return s.repo.Get(ctx, id)
}

var ErrForbidden = errors.New("forbidden")
var ErrInvalidStatusMove = errors.New("invalid status move")

var allowedStatusMoves = map[string]map[string]bool{
	"active":   {"sold": true, "archived": true},
	"archived": {"active": true},
	"sold":     {},
}

func (s *Service) ChangeStatus(ctx context.Context, id, status, actorID string, isAdmin bool) (Listing, error) {
	l, err := s.repo.Get(ctx, id)
	if err != nil {
		return Listing{}, err
	}
	if l.OwnerID == nil || (*l.OwnerID != actorID && !isAdmin) {
		return Listing{}, ErrForbidden
	}
	if !allowedStatusMoves[l.Status][status] {
		return Listing{}, ErrInvalidStatusMove
	}
	return s.repo.UpdateStatus(ctx, id, status)
}

func (s *Service) MyListings(ctx context.Context, ownerID string) ([]Listing, error) {
	return s.repo.ListByOwner(ctx, ownerID)
}

func (s *Service) Patch(ctx context.Context, id string, req PatchRequest, actorID string, isAdmin bool) (Listing, error) {
	if err := req.Validate(); err != nil {
		return Listing{}, err
	}
	l, err := s.repo.Get(ctx, id)
	if err != nil {
		return Listing{}, err
	}
	if l.OwnerID == nil || (*l.OwnerID != actorID && !isAdmin) {
		return Listing{}, ErrForbidden
	}
	return s.repo.Patch(ctx, id, req)
}

func (s *Service) Delete(ctx context.Context, id string, actorID string, isAdmin bool) error {
	l, err := s.repo.Get(ctx, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return err
		}
		return err
	}
	if l.OwnerID == nil || (*l.OwnerID != actorID && !isAdmin) {
		return ErrForbidden
	}
	return s.repo.SoftDelete(ctx, id)
}
