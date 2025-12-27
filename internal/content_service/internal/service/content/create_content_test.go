package content

import (
	"context"
	"errors"
	"testing"

	v1 "github.com/Memnik1/content_review_platform/api/gen/content_service/v1"
	"github.com/Memnik1/content_review_platform/internal/content_service/internal/domain"
	"github.com/Memnik1/content_review_platform/internal/content_service/internal/service/content/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type CreateContentSuite struct {
	suite.Suite
	service   *ContentService
	store     *mocks.ContentStore
	publisher *mocks.EventPublisher
}

func (s *CreateContentSuite) SetupTest() {
	s.store = new(mocks.ContentStore)
	s.publisher = new(mocks.EventPublisher)
	s.service = &ContentService{
		contentStore: s.store,
		publisher:    s.publisher,
	}
}

func (s *CreateContentSuite) TestValidationErrors() {
	cases := []struct {
		name     string
		authorID string
		title    string
		body     string
		wantErr  string
	}{
		{"empty author id", "", "title", "valid body text", "invalid author_id"},
		{"empty title", "author", "", "valid body text", "title must be between 1 and 200 characters"},
		{"title too long", "author", string(make([]byte, 201)), "valid body text", "title must be between 1 and 200 characters"},
		{"body too short", "author", "title", "short", "body must be at least 10 characters"},
	}

	for _, tt := range cases {
		s.Run(tt.name, func() {
			c, err := s.service.CreateContent(context.Background(), tt.authorID, tt.title, tt.body)
			existErr := ""
			if err != nil {
				existErr = err.Error()
			}
			assert.Nil(s.T(), c)
			assert.Equal(s.T(), tt.wantErr, existErr)
		})
	}
}

func (s *CreateContentSuite) TestStoreError() {
	s.store.On("Create", mock.Anything, mock.AnythingOfType("*domain.Content")).Return(errors.New("db error"))

	c, err := s.service.CreateContent(context.Background(), "author", "title", "valid body text")
	want := "failed to create content"
	exist := ""
	if err != nil {
		exist = err.Error()
	}
	assert.Nil(s.T(), c)
	assert.Contains(s.T(), exist, want)

	s.store.AssertExpectations(s.T())
}

func (s *CreateContentSuite) TestPublishError() {
	s.store.On("Create", mock.Anything, mock.AnythingOfType("*domain.Content")).Return(nil)
	s.publisher.On("PublishContentCreated", mock.Anything, mock.AnythingOfType("*v1.ContentCreated")).Return(errors.New("kafka error"))

	c, err := s.service.CreateContent(context.Background(), "author", "title", "valid body text")
	want := "failed to publish event"
	exist := ""
	if err != nil {
		exist = err.Error()
	}
	assert.Nil(s.T(), c)
	assert.Contains(s.T(), exist, want)

	s.store.AssertExpectations(s.T())
	s.publisher.AssertExpectations(s.T())
}

func (s *CreateContentSuite) TestSuccess() {
	s.store.On("Create", mock.Anything, mock.AnythingOfType("*domain.Content")).
		Run(func(args mock.Arguments) {
			c := args.Get(1).(*domain.Content)
			assert.NotEmpty(s.T(), c.ID)
			assert.Equal(s.T(), domain.StatusPending, c.Status)
		}).Return(nil)

	s.publisher.On("PublishContentCreated", mock.Anything, mock.AnythingOfType("*v1.ContentCreated")).
		Run(func(args mock.Arguments) {
			event := args.Get(1).(*v1.ContentCreated)
			assert.NotEmpty(s.T(), event.ContentID)
			assert.Equal(s.T(), "author", event.AuthorID)
		}).Return(nil)

	c, err := s.service.CreateContent(context.Background(), "author", "title", "valid body text")

	assert.NoError(s.T(), err)
	assert.NotNil(s.T(), c)
	assert.Equal(s.T(), "author", c.AuthorID)
	assert.Equal(s.T(), "title", c.Title)
	assert.Equal(s.T(), domain.StatusPending, c.Status)

	s.store.AssertExpectations(s.T())
	s.publisher.AssertExpectations(s.T())
}

func TestCreateContentSuite(t *testing.T) {
	suite.Run(t, new(CreateContentSuite))
}
