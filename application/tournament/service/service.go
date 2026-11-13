package service

import (
	"context"

	"github.com/nugrohoac/volley-tournament-backend/infrastructure/store/repository/tournament"
	"github.com/nugrohoac/volley-tournament-backend/model"
)

type Service interface {
	GetActive(ctx context.Context) (*model.Tournament, error)
}

type service struct {
	repo tournament.Repository
}

func (s service) GetActive(ctx context.Context) (*model.Tournament, error) {
	return s.repo.GetActive(ctx)
}

func New(repo tournament.Repository) Service {
	return service{repo: repo}
}
