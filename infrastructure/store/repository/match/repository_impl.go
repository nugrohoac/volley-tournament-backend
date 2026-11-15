package match

import (
	"context"
	"database/sql"
	"log"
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

func (r repo) Fetch(ctx context.Context, filter model.MatchFilter) ([]*model.Match, error) {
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
		OrderBy("m.scheduled_at ASC", "m.id ASC")

	if filter.TournamentID > 0 {
		qSelect = qSelect.Where(sq.Eq{"m.tournament_id": filter.TournamentID})
	}

	if !filter.Date.IsZero() {
		qSelect = qSelect.Where(sq.Eq{"DATE(m.scheduled_at)": filter.Date.Format(time.DateOnly)})
	}

	query, args, err := qSelect.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	defer func() {
		if errClose := rows.Close(); errClose != nil {
			log.Println("rows close err:", errClose)
		}
	}()

	matches := make([]*model.Match, 0)
	for rows.Next() {
		var (
			firstLogo  sql.NullString
			secondLogo sql.NullString
		)
		m := model.Match{}
		err = rows.Scan(
			&m.ID,
			&m.TournamentID,
			&m.FirstTeamID,
			&m.FirstTeam.Name,
			&m.FirstTeam.Neighborhood,
			&firstLogo,
			&m.SecondTeam.ID,
			&m.SecondTeam.Name,
			&m.SecondTeam.Neighborhood,
			&secondLogo,
			&m.RoundName,
			&m.RefereeName,
			&m.ScheduleAt,
			&m.BestOfSets,
			&m.FirstTeamSetsWon,
			&m.SecondTeamSetsWon,
			&m.Status,
		)
		if err != nil {
			return nil, err
		}

		if firstLogo.Valid {
			m.FirstTeam.Logo = firstLogo.String
		}

		if secondLogo.Valid {
			m.SecondTeam.Logo = secondLogo.String
		}

		matches = append(matches, &m)
	}

	return matches, nil
}
