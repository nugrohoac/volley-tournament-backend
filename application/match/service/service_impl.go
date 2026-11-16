package service

import (
	"context"
	"time"

	"github.com/nugrohoac/volley-tournament-backend/infrastructure/store/repository/match"
	"github.com/nugrohoac/volley-tournament-backend/model"
)

type service struct {
	repo match.Repository
}

func New(repo match.Repository) Service {
	return service{repo}
}

func (s service) Fetch(ctx context.Context, filter model.MatchFilter) (*model.MatchListResponse, error) {
	if filter.Date.IsZero() {
		filter.Date = time.Now()
	}

	matches, err := s.repo.Fetch(ctx, filter)
	if err != nil {
		return nil, err
	}

	return &model.MatchListResponse{Matches: matches}, nil
}
