package mongo

import (
	"context"
	"emperror.dev/errors"
	"github.com/Memnik1/content_review_platform/internal/review_service/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func (r *MongoReviewStorage) GetByContentID(ctx context.Context, contentID string) (*domain.Review, error) {
	var review domain.Review
	filter := bson.M{"content_id": contentID}
	err := r.collection.FindOne(ctx, filter).Decode(&review)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, errors.Wrap(err, "review not found")
	}
	if err != nil {
		return nil, errors.Wrap(err, "failed to get review")
	}
	return &review, nil
}
