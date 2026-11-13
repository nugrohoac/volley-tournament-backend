package match

import (
	"context"
	"database/sql"

	sq "github.com/Masterminds/squirrel"
	"github.com/nugrohoac/volley-tournament-backend/model"
)

type repo struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return repo{db: db}
}

func (r repo) Fetch(ctx context.Context, filter model.MatchFilter) (string, error) {
	sq.Select("").From("match")

	//TODO implement me
	panic("implement me")
}
