package postgres

import (
	"context"
	"emperror.dev/errors"
	"github.com/Masterminds/squirrel"
	"github.com/Memnik1/content_review_platform/internal/content_service/internal/domain"
)

func (r *Postgres) GetByID(ctx context.Context, id string) (*domain.Content, error) {
	query := r.getByIdQuery(id)
	queryText, args, err := query.ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "generate query error")
	}
	var content domain.Content
	err = r.db.QueryRow(ctx, queryText, args...).Scan(
		&content.ID,
		&content.AuthorID,
		&content.Title,
		&content.Body,
		&content.Status,
		&content.CreatedAt,
		&content.UpdatedAt,
	)
	if err != nil {
		return nil, errors.Wrap(err, "failed to scan content")
	}
	return &content, nil
}

func (r *Postgres) getByIdQuery(id string) squirrel.Sqlizer {
	q := squirrel.
		Select("*").
		From(tableName).
		Where(squirrel.Eq{IDСolumnName: id}).
		PlaceholderFormat(squirrel.Dollar)
	return q
}
