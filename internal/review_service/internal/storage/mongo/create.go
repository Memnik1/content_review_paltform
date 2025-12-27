package mongo

import (
	"context"
	"emperror.dev/errors"
	"github.com/Memnik1/content_review_platform/internal/review_service/internal/domain"
)

func (r *MongoReviewStorage) Create(ctx context.Context, review *domain.Review) error {
	_, err := r.collection.InsertOne(ctx, review)
	if err != nil {
		return errors.Wrap(err, "failed to create review")
	}
	return nil
}
