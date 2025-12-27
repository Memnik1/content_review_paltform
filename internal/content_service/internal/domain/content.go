package domain

import "time"

type ContentStatus string

const (
	StatusPending  ContentStatus = "PENDING"
	StatusApproved ContentStatus = "APPROVED"
	StatusRejected ContentStatus = "REJECTED"
)

type Content struct {
	ID        string
	AuthorID  string
	Title     string
	Body      string
	Status    ContentStatus
	CreatedAt time.Time
	UpdatedAt time.Time
}
