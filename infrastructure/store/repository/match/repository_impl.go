package match

import (
	"context"
	"database/sql"
	"time"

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
	qSelect := sq.Select(
		"m.id",
		"m.tournament_id",
		"m.first_team_id",
		"t1.name AS first_team_name",
		"t1.neighborhood AS first_team_neighborhood",
		"t1.logo AS first_team_logo",
		"m.second_team_id",
		"t2.name AS second_team_name",
		"t2.neighborhood AS second_team_neighborhood",
		"t2.logo AS second_team_logo",
		"m.winner_team_id",
		"tw.name AS winner_team_name",
		"tw.neighborhood AS winner_team_neighborhood",
		"m.match_number",
		"m.round_name",
		"m.referee_name",
		"m.scheduled_at",
		"m.best_of_sets",
		"m.first_team_sets_won",
		"m.second_team_sets_won",
		"m.status",
	).From("matches m").
		Join("teams t1 ON m.first_team_id = t1.id").
		Join("teams t2 ON m.second_team_id = t2.id").
		LeftJoin("teams tw ON m.winner_team_id = tw.id").
		OrderBy("(m.match_number IS NULL) ASC", "m.match_number ASC")

	if filter.TournamentID > 0 {
		qSelect = qSelect.Where(sq.Eq{"m.tournament_id": filter.TournamentID})
	}

	if !filter.Date.IsZero() {
		qSelect = qSelect.Where(sq.Eq{"DATE(m.scheduled_at) = ?": filter.Date.Format(time.DateOnly)})
	}

	query, args, err := qSelect.ToSql()
	if err != nil {
		return nil, err
	}

	//TODO implement me
	panic("implement me")
}
