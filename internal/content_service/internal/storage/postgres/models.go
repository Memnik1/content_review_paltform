package postgres

import "time"

type Content struct {
	ID        string    `db:"id"`
	AuthorID  string    `db:"author_id"`
	Title     string    `db:"title"`
	Body      string    `db:"body"`
	Status    string    `db:"status"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

const (
	tableName = "contents"

	IDСolumnName    = "id"
	AuthorIdColumn  = "author_id"
	TitleColumn     = "title"
	BodyColumn      = "body"
	StatusColumn    = "status"
	CreatedAtColumn = "created_at"
	UpdatedAtColumn = "updated_at"
)
