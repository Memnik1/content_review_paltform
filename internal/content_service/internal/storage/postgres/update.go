package postgres

import (
	"context"
	"emperror.dev/errors"
	"github.com/Masterminds/squirrel"
	"github.com/Memnik1/content_review_platform/internal/content_service/internal/domain"
)

func (r *Postgres) UpdateStatus(ctx context.Context, id string, status domain.ContentStatus) error {
	query := r.updateStatusQuery(id, status)
	queryText, args, err := query.ToSql()
	if err != nil {
		return errors.Wrap(err, "generate query error")
	}
	_, err = r.db.Exec(ctx, queryText, args...)
	if err != nil {
		err = errors.Wrap(err, "exeс query")
	}
	return nil
}

func (r *Postgres) updateStatusQuery(id string, status domain.ContentStatus) squirrel.Sqlizer {
	q := squirrel.
		Update(tableName).
		Set(StatusColumn, string(status)).
		Where(squirrel.Eq{IDСolumnName: id}).
		PlaceholderFormat(squirrel.Dollar)
	return q
}
