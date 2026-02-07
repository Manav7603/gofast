package main

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const itemsCollection = "items"

type mongoStore struct {
	coll *mongo.Collection
}

// NewMongoStore returns a Store that persists items in MongoDB.
func NewMongoStore(db *mongo.Database) Store {
	return &mongoStore{coll: db.Collection(itemsCollection)}
}

func (m *mongoStore) ListItems(userID string) ([]Item, error) {
	ctx := context.Background()
	filter := bson.M{}
	if userID != "" {
		filter["user_id"] = userID
	}
	cur, err := m.coll.Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "id", Value: 1}}))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var list []Item
	if err := cur.All(ctx, &list); err != nil {
		return nil, err
	}
	return list, nil
}

func (m *mongoStore) GetItem(id, userID string) (Item, error) {
	ctx := context.Background()
	filter := bson.M{"id": id}
	if userID != "" {
		filter["user_id"] = userID
	}
	var item Item
	err := m.coll.FindOne(ctx, filter).Decode(&item)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return Item{}, ErrNotFound
		}
		return Item{}, err
	}
	return item, nil
}

func (m *mongoStore) CreateItem(item Item) error {
	ctx := context.Background()
	_, err := m.coll.InsertOne(ctx, item)
	return err
}

func (m *mongoStore) UpdateItem(id string, item Item) error {
	ctx := context.Background()
	item.ID = id
	filter := bson.M{"id": id}
	if item.UserID != "" {
		filter["user_id"] = item.UserID
	}
	res, err := m.coll.ReplaceOne(ctx, filter, item)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}

func (m *mongoStore) DeleteItem(id, userID string) error {
	ctx := context.Background()
	filter := bson.M{"id": id}
	if userID != "" {
		filter["user_id"] = userID
	}
	res, err := m.coll.DeleteOne(ctx, filter)
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return ErrNotFound
	}
	return nil
}
