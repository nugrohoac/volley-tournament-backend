package service

import (
	"context"

	"github.com/nugrohoac/volley-tournament-backend/model"
)

type Service interface {
	Fetch(ctx context.Context, filter model.MatchFilter) (*model.MatchListResponse, error)
}
