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

func (s *Service) Create(ctx context.Context, req CreateRequest) (Listing, error) {
	if err := req.Validate(); err != nil {
		return Listing{}, err
	}
	return s.repo.Create(ctx, req)
}

func (s *Service) List(ctx context.Context) ([]Listing, error) {
	return s.repo.List(ctx)
}

func (s *Service) Get(ctx context.Context, id string) (Listing, error) {
	return s.repo.Get(ctx, id)
}

func (s *Service) Patch(ctx context.Context, id string, req PatchRequest) (Listing, error) {
	if err := req.Validate(); err != nil {
		return Listing{}, err
	}
	if _, err := s.repo.Get(ctx, id); err != nil {
		return Listing{}, err
	}
	return s.repo.Patch(ctx, id, req)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	if _, err := s.repo.Get(ctx, id); err != nil {
		if errors.Is(err, ErrNotFound) {
			return err
		}
		return err
	}
	return s.repo.SoftDelete(ctx, id)
}
