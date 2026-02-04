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

func (m *mongoStore) ListItems() ([]Item, error) {
	ctx := context.Background()
	cur, err := m.coll.Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "id", Value: 1}}))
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

func (m *mongoStore) GetItem(id string) (Item, error) {
	ctx := context.Background()
	var item Item
	err := m.coll.FindOne(ctx, bson.M{"id": id}).Decode(&item)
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
	res, err := m.coll.ReplaceOne(ctx, bson.M{"id": id}, item)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}

func (m *mongoStore) DeleteItem(id string) error {
	ctx := context.Background()
	res, err := m.coll.DeleteOne(ctx, bson.M{"id": id})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return ErrNotFound
	}
	return nil
}
