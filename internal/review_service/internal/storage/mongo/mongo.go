package mongo

import (
	"go.mongodb.org/mongo-driver/mongo"
)

type MongoReviewStorage struct {
	collection *mongo.Collection
}

func NewMongoReviewRepository(db *mongo.Database) *MongoReviewStorage {
	return &MongoReviewStorage{
		collection: db.Collection("reviews"),
	}
}

func (r *MongoReviewStorage) Collection() *mongo.Collection {
	return r.collection
}
