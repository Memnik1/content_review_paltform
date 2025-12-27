package content

import (
	"context"
	"testing"

	"github.com/Memnik1/content_review_platform/internal/content_service/internal/domain"
	"github.com/Memnik1/content_review_platform/internal/content_service/internal/service/content/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type ListContentSuite struct {
	suite.Suite
	service *ContentService
	store   *mocks.ContentStore
}

func (s *ListContentSuite) SetupTest() {
	s.store = new(mocks.ContentStore)
	s.service = &ContentService{contentStore: s.store}
}

func (s *ListContentSuite) TestDefaultLimitOffset() {
	want := []*domain.Content{{ID: "1"}}
	s.store.On("List", mock.Anything, uint64(10), uint64(0)).Return(want, nil)

	exist, err := s.service.ListContents(context.Background(), 0, 0)

	assert.NoError(s.T(), err)
	assert.Equal(s.T(), want, exist)

	s.store.AssertExpectations(s.T())
}

func (s *ListContentSuite) TestCustomLimitOffset() {
	want := []*domain.Content{{ID: "2"}}
	s.store.On("List", mock.Anything, uint64(50), uint64(5)).Return(want, nil)

	exist, err := s.service.ListContents(context.Background(), 50, 5)

	assert.NoError(s.T(), err)
	assert.Equal(s.T(), want, exist)

	s.store.AssertExpectations(s.T())
}

func (s *ListContentSuite) TestLimitOffsetEdges() {
	want := []*domain.Content{{ID: "max"}}
	s.store.On("List", mock.Anything, uint64(100), uint64(0)).Return(want, nil)
	exist, err := s.service.ListContents(context.Background(), 200, 0)
	assert.NoError(s.T(), err)
	assert.Equal(s.T(), want, exist)

	want = []*domain.Content{{ID: "offset0"}}
	s.store.On("List", mock.Anything, uint64(10), uint64(0)).Return(want, nil)
	exist, err = s.service.ListContents(context.Background(), 10, 0)
	assert.NoError(s.T(), err)
	assert.Equal(s.T(), want, exist)

	s.store.AssertExpectations(s.T())
}

func TestListContentSuite(t *testing.T) {
	suite.Run(t, new(ListContentSuite))
}
