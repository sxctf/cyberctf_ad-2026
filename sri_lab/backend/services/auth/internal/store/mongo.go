package store

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"nii-portal/pkg/mongox"
)

type mongoStore struct{ c *mongo.Collection }

func NewMongo(ctx context.Context, db *mongo.Database) (Store, error) {
	c := db.Collection("users")
	_, err := c.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "username_key", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		return nil, fmt.Errorf("users index: %w", err)
	}
	return &mongoStore{c: c}, nil
}

func (s *mongoStore) Create(ctx context.Context, u *User) error {
	u.UsernameKey = Key(u.Username)
	_, err := s.c.InsertOne(ctx, u)
	if mongox.IsDuplicate(err) {
		return ErrExists
	}
	return err
}

func (s *mongoStore) ByUsername(ctx context.Context, username string) (*User, error) {
	return s.one(ctx, bson.D{{Key: "username_key", Value: Key(username)}})
}

func (s *mongoStore) ByID(ctx context.Context, id string) (*User, error) {
	return s.one(ctx, bson.D{{Key: "_id", Value: id}})
}

func (s *mongoStore) Upsert(ctx context.Context, u *User) error {
	u.UsernameKey = Key(u.Username)
	_, err := s.c.UpdateOne(ctx,
		bson.D{{Key: "username_key", Value: u.UsernameKey}},
		bson.D{
			{Key: "$set", Value: bson.D{
				{Key: "username", Value: u.Username},
				{Key: "display_name", Value: u.DisplayName},
				{Key: "password_hash", Value: u.PasswordHash},
				{Key: "role", Value: u.Role},
			}},
			{Key: "$setOnInsert", Value: bson.D{
				{Key: "_id", Value: u.ID},
				{Key: "created_at", Value: u.CreatedAt},
			}},
		},
		options.Update().SetUpsert(true))
	return err
}

func (s *mongoStore) one(ctx context.Context, f bson.D) (*User, error) {
	var u User
	if err := s.c.FindOne(ctx, f).Decode(&u); err != nil {
		if mongox.IsNotFound(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}
