package domain

import "time"

type ReviewStatus string

const (
	ReviewApproved ReviewStatus = "APPROVED"
	ReviewRejected ReviewStatus = "REJECTED"
)

type Review struct {
	ID         string
	ContentID  string
	Status     ReviewStatus
	Violations []Violation
	ReviewedAt time.Time
}

type Violation struct {
	Rule        string
	Description string
	Severity    string
}

type ContentData struct {
	ID        string
	AuthorID  string
	Title     string
	Body      string
	Status    string
	CreatedAt time.Time
}

type ContentCreatedEvent struct {
	ContentID string
	AuthorID  string
	Title     string
	Body      string
	CreatedAt time.Time
}

type Message struct {
	Key   string
	Value []byte
}
