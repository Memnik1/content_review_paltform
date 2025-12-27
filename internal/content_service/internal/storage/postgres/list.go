package postgres

import (
	"context"
	"emperror.dev/errors"
	"github.com/Masterminds/squirrel"
	"github.com/Memnik1/content_review_platform/internal/content_service/internal/domain"
)

func (r *Postgres) List(ctx context.Context, limit, offset uint64) ([]*domain.Content, error) {
	query := r.listQuery(limit, offset)
	queryText, args, err := query.ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "generate query error")
	}
	rows, err := r.db.Query(ctx, queryText, args...)
	if err != nil {
		return nil, errors.Wrap(err, "exec query")
	}
	defer rows.Close()
	var contents []*domain.Content
	for rows.Next() {
		var c domain.Content
		if err = rows.Scan(&c.ID, &c.AuthorID, &c.Title, &c.Body, &c.Status, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, errors.Wrap(err, "failed to scan row")
		}
		contents = append(contents, &c)
	}
	return contents, nil
}

func (r *Postgres) listQuery(limit, offset uint64) squirrel.Sqlizer {
	q := squirrel.
		Select("*").
		From(tableName).
		Limit(limit).
		Offset(offset).
		PlaceholderFormat(squirrel.Dollar)
	return q
}
