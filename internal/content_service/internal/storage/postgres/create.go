package postgres

import (
	"context"
	"emperror.dev/errors"
	"github.com/Masterminds/squirrel"
	"github.com/Memnik1/content_review_platform/internal/content_service/internal/domain"
	"time"
)

func (r *Postgres) Create(ctx context.Context, content *domain.Content) error {
	query := r.createQuery(content)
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

func (r *Postgres) createQuery(content *domain.Content) squirrel.Sqlizer {
	now := time.Now()
	m := Content{
		ID:        content.ID,
		AuthorID:  content.AuthorID,
		Title:     content.Title,
		Body:      content.Body,
		Status:    string(content.Status),
		CreatedAt: now,
		UpdatedAt: now,
	}
	q := squirrel.Insert(tableName).Columns(IDСolumnName, AuthorIdColumn, TitleColumn,
		BodyColumn, StatusColumn, CreatedAtColumn, UpdatedAtColumn).PlaceholderFormat(squirrel.Dollar)
	q = q.Values(m.ID, m.AuthorID, m.Title, m.Body, m.Status, m.CreatedAt, m.UpdatedAt)
	return q
}
