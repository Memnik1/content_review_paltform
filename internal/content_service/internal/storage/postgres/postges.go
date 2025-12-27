package postgres

import (
	"context"
	"emperror.dev/errors"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Postgres struct {
	db *pgxpool.Pool
}

func NewPostgres(conn string) (*Postgres, error) {
	fmt.Println(conn)
	ctx := context.Background()
	config, err := pgxpool.ParseConfig(conn)
	if err != nil {
		return nil, err
	}
	db, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка подключения")
	}
	storage := &Postgres{
		db: db,
	}
	err = storage.initTables(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "cannot init tables")
	}
	return storage, nil
}

func (r *Postgres) initTables(ctx context.Context) error {
	query := `
	CREATE TABLE IF NOT EXISTS contents (
		id uuid PRIMARY KEY,
		author_id VARCHAR(36) NOT NULL,
		title VARCHAR(200) NOT NULL,
		body TEXT NOT NULL,
		status VARCHAR(20) NOT NULL DEFAULT 'PENDING',
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_contents_author_id ON contents(author_id);
	CREATE INDEX IF NOT EXISTS idx_contents_status ON contents(status);
	CREATE INDEX IF NOT EXISTS idx_contents_created_at ON contents(created_at DESC);
	`
	_, err := r.db.Exec(ctx, query)
	return err
}
