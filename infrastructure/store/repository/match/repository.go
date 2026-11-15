package match

import (
	"context"

	"github.com/nugrohoac/volley-tournament-backend/model"
)

type Repository interface {
	Fetch(ctx context.Context, filter model.MatchFilter) ([]*model.Match, error)
}
