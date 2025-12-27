package mongo

import (
	"context"
	"emperror.dev/errors"
	"github.com/Memnik1/content_review_platform/internal/review_service/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func (r *MongoReviewStorage) List(ctx context.Context, limit, offset int) ([]*domain.Review, error) {
	opts := options.Find().
		SetLimit(int64(limit)).
		SetSkip(int64(offset)).
		SetSort(bson.D{{Key: "reviewed_at", Value: -1}})
	cursor, err := r.collection.Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, errors.Wrap(err, "failed to list reviews")
	}
	defer cursor.Close(ctx)
	var reviews []*domain.Review
	if err = cursor.All(ctx, &reviews); err != nil {
		return nil, errors.Wrap(err, "failed to decode reviews")
	}
	return reviews, nil
}
