package content

import (
	"context"
	"errors"
	"testing"

	"github.com/Memnik1/content_review_platform/internal/content_service/internal/domain"
	"github.com/Memnik1/content_review_platform/internal/content_service/internal/service/content/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type GetContentSuite struct {
	suite.Suite
	service *ContentService
	store   *mocks.ContentStore
}

func (s *GetContentSuite) SetupTest() {
	s.store = new(mocks.ContentStore)
	s.service = &ContentService{contentStore: s.store}
}

func (s *GetContentSuite) TestValidationError() {
	c, err := s.service.GetContent(context.Background(), "")
	var wantErr = "invalid content id"
	var existErr = ""
	if err != nil {
		existErr = err.Error()
	}
	assert.Nil(s.T(), c)
	assert.Equal(s.T(), wantErr, existErr)
}

func (s *GetContentSuite) TestStoreError() {
	s.store.On("GetByID", mock.Anything, "id1").Return(nil, errors.New("not found"))

	c, err := s.service.GetContent(context.Background(), "id1")

	var wantErr = "not found"
	var existErr = ""
	if err != nil {
		existErr = err.Error()
	}
	assert.Nil(s.T(), c)
	assert.Equal(s.T(), wantErr, existErr)

	s.store.AssertExpectations(s.T())
}

func (s *GetContentSuite) TestSuccess() {
	expected := &domain.Content{ID: "id1"}
	s.store.On("GetByID", mock.Anything, "id1").Return(expected, nil)

	c, err := s.service.GetContent(context.Background(), "id1")

	assert.NoError(s.T(), err)
	assert.Equal(s.T(), expected, c)

	s.store.AssertExpectations(s.T())
}

func TestGetContentSuite(t *testing.T) {
	suite.Run(t, new(GetContentSuite))
}
