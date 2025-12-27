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

type UpdateStatusSuite struct {
	suite.Suite
	service *ContentService
	store   *mocks.ContentStore
}

func (s *UpdateStatusSuite) SetupTest() {
	s.store = new(mocks.ContentStore)
	s.service = &ContentService{contentStore: s.store}
}

func (s *UpdateStatusSuite) TestValidationError() {
	err := s.service.UpdateStatus(context.Background(), "", domain.StatusPending)
	want := "invalid content id"
	exist := ""
	if err != nil {
		exist = err.Error()
	}
	assert.Equal(s.T(), want, exist)

	err = s.service.UpdateStatus(context.Background(), "id1", "invalid-status")
	want = "invalid status"
	exist = ""
	if err != nil {
		exist = err.Error()
	}
	assert.Equal(s.T(), want, exist)
}

func (s *UpdateStatusSuite) TestStoreError() {
	s.store.On("UpdateStatus", mock.Anything, "id1", domain.StatusApproved).Return(errors.New("db error"))
	err := s.service.UpdateStatus(context.Background(), "id1", domain.StatusApproved)
	want := "db error"
	exist := ""
	if err != nil {
		exist = err.Error()
	}
	assert.Equal(s.T(), want, exist)
	s.store.AssertExpectations(s.T())
}

func (s *UpdateStatusSuite) TestSuccess() {
	s.store.On("UpdateStatus", mock.Anything, "id1", domain.StatusRejected).Return(nil)
	err := s.service.UpdateStatus(context.Background(), "id1", domain.StatusRejected)
	assert.NoError(s.T(), err)
	s.store.AssertExpectations(s.T())
}

func TestUpdateStatusSuite(t *testing.T) {
	suite.Run(t, new(UpdateStatusSuite))
}
