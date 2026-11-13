package tournament

import (
	"context"

	"github.com/nugrohoac/volley-tournament-backend/constant/enum"
	"github.com/nugrohoac/volley-tournament-backend/model"
)

type Repository interface {
	Store(ctx context.Context, t model.Tournament) (*model.Tournament, error)
	UpdateStatus(ctx context.Context, ID uint64, status enum.TournamentStatus, actor string) error
	GetActive(ctx context.Context) (*model.Tournament, error)
}
