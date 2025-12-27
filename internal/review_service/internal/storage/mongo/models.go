package mongo

import "time"

type ReviewStatus string

const (
	ReviewApproved ReviewStatus = "APPROVED"
	ReviewRejected ReviewStatus = "REJECTED"
)

type Review struct {
	ID         string       `bson:"_id,omitempty"`
	ContentID  string       `bson:"content_id"`
	Status     ReviewStatus `bson:"status"`
	Violations []Violation  `bson:"violations,omitempty"`
	ReviewedAt time.Time    `bson:"reviewed_at"`
}

type Violation struct {
	Rule        string `bson:"rule" json:"rule"`
	Description string `bson:"description" json:"description"`
	Severity    string `bson:"severity" json:"severity"`
}

type ContentData struct {
	ID        string    `bson:"id" json:"id"`
	AuthorID  string    `bson:"author_id" json:"author_id"`
	Title     string    `bson:"title" json:"title"`
	Body      string    `bson:"body" json:"body"`
	Status    string    `bson:"status" json:"status"`
	CreatedAt time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time `bson:"updated_at" json:"updated_at"`
}

type ContentCreatedEvent struct {
	ContentID string    `json:"content_id"`
	AuthorID  string    `json:"author_id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}
