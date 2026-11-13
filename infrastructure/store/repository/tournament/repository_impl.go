package tournament

import (
	"context"
	"database/sql"
	"time"

	"github.com/nugrohoac/volley-tournament-backend/constant/enum"
	"github.com/nugrohoac/volley-tournament-backend/model"

	sq "github.com/Masterminds/squirrel"
)

type repo struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return repo{db: db}
}

func (r repo) Store(ctx context.Context, t model.Tournament) (*model.Tournament, error) {
	query, args, err := sq.Insert("tournaments").
		Columns("name", "description", "location", "start_date", "end_date", "status").
		Values(t.Name, t.Description, t.Location, t.StartDate.Format(time.DateOnly), t.EndDate.Format(time.DateOnly), t.Status).
		ToSql()
	if err != nil {
		return nil, err
	}

	result, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	t.ID = uint64(id)
	return &t, nil
}

func (r repo) UpdateStatus(ctx context.Context, ID uint64, status enum.TournamentStatus, actor string) error {
	query, args, err := sq.Update("tournaments").
		SetMap(sq.Eq{"status": status, "updated_by": actor}).
		Where(sq.Eq{"id": ID}).
		ToSql()
	if err != nil {
		return err
	}

	if _, err = r.db.ExecContext(ctx, query, args...); err != nil {
		return err
	}

	return nil
}

func (r repo) GetActive(ctx context.Context) (*model.Tournament, error) {
	query, args, err := sq.Select("id", "name", "description", "location", "start_date", "end_date", "status").
		From("tournaments").
		Where(sq.Eq{"status": "ACTIVE"}).
		ToSql()
	if err != nil {
		return nil, err
	}

	var t model.Tournament
	row := r.db.QueryRowContext(ctx, query, args...)
	if err = row.Scan(
		&t.ID,
		&t.Name,
		&t.Description,
		&t.Location,
		&t.StartDate,
		&t.EndDate,
		&t.Status,
	); err != nil {
		return nil, err
	}

	return &t, nil
}
