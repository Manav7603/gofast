package main

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const usersCollection = "users"

func initUsers() error {
	return initUsersCollection()
}

func initUsersCollection() error {
	ctx := context.Background()
	_, err := DB.Collection(usersCollection).Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "email", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		return err
	}
	_, err = DB.Collection(usersCollection).Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "google_id", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
	return err
}

// EnsureUser finds a user by email or google_id, or creates one. Returns user ID.
func EnsureUser(email, name, googleID string) (string, error) {
	if email == "" {
		return "", errors.New("email required")
	}
	ctx := context.Background()
	coll := DB.Collection(usersCollection)
	var u struct {
		ID string `bson:"id"`
	}
	if googleID != "" {
		err := coll.FindOne(ctx, bson.M{"google_id": googleID}).Decode(&u)
		if err == nil {
			_, _ = coll.UpdateOne(ctx, bson.M{"id": u.ID}, bson.M{"$set": bson.M{"name": name}})
			return u.ID, nil
		}
		if !errors.Is(err, mongo.ErrNoDocuments) {
			return "", err
		}
	}
	err := coll.FindOne(ctx, bson.M{"email": email}).Decode(&u)
	if err == nil {
		if googleID != "" {
			_, _ = coll.UpdateOne(ctx, bson.M{"id": u.ID}, bson.M{"$set": bson.M{"google_id": googleID, "name": name}})
		}
		return u.ID, nil
	}
	if !errors.Is(err, mongo.ErrNoDocuments) {
		return "", err
	}
	id := uuid.New().String()
	doc := bson.M{"id": id, "email": email, "name": name}
	if googleID != "" {
		doc["google_id"] = googleID
	}
	_, err = coll.InsertOne(ctx, doc)
	return id, err
}
