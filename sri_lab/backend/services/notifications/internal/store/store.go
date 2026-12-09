package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"nii-portal/pkg/mongox"
)

var (
	ErrNotFound = errors.New("not found")
	ErrExists   = errors.New("already exists")
)

type Notification struct {
	ID          string     `bson:"_id"`
	RecipientID string     `bson:"recipient_id"`
	Kind        int32      `bson:"kind"`
	Title       string     `bson:"title"`
	Body        string     `bson:"body"`
	Topic       string     `bson:"topic,omitempty"`
	Read        bool       `bson:"read"`
	CreatedAt   time.Time  `bson:"created_at"`
	RemindAt    *time.Time `bson:"remind_at,omitempty"`
}

type Subscription struct {
	ID        string    `bson:"_id"`
	UserID    string    `bson:"user_id"`
	Topic     string    `bson:"topic"`
	CreatedAt time.Time `bson:"created_at"`
}

type Store struct {
	notifications *mongo.Collection
	subscriptions *mongo.Collection
}

func New(ctx context.Context, db *mongo.Database) (*Store, error) {
	s := &Store{notifications: db.Collection("notifications"), subscriptions: db.Collection("subscriptions")}
	if _, err := s.notifications.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "recipient_id", Value: 1}, {Key: "created_at", Value: -1}}},
		{Keys: bson.D{{Key: "recipient_id", Value: 1}, {Key: "read", Value: 1}}},
	}); err != nil {
		return nil, fmt.Errorf("notifications indexes: %w", err)
	}
	if _, err := s.subscriptions.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "user_id", Value: 1}, {Key: "topic", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "topic", Value: 1}}},
	}); err != nil {
		return nil, fmt.Errorf("subscriptions indexes: %w", err)
	}
	return s, nil
}

func (s *Store) Insert(ctx context.Context, n ...*Notification) error {
	if len(n) == 0 {
		return nil
	}
	docs := make([]any, len(n))
	for i := range n {
		docs[i] = n[i]
	}
	_, err := s.notifications.InsertMany(ctx, docs, options.InsertMany().SetOrdered(false))
	return err
}

func (s *Store) List(ctx context.Context, recipientID, topic string, unreadOnly bool, limit, offset int64) ([]Notification, error) {
	var f bson.D
	if topic != "" {

		f = bson.D{{Key: "topic", Value: topic}}
	} else {
		f = bson.D{{Key: "recipient_id", Value: recipientID}}
	}
	if unreadOnly {
		f = append(f, bson.E{Key: "read", Value: false})
	}
	cur, err := s.notifications.Find(ctx, f, options.Find().
		SetSort(bson.D{{Key: "created_at", Value: -1}, {Key: "_id", Value: 1}}).
		SetLimit(limit).SetSkip(offset).SetMaxTime(5*time.Second))
	if err != nil {
		return nil, err
	}
	out := []Notification{}
	return out, cur.All(ctx, &out)
}

func (s *Store) CountUnread(ctx context.Context, recipientID string) (int64, error) {
	return s.notifications.CountDocuments(ctx, bson.D{{Key: "recipient_id", Value: recipientID}, {Key: "read", Value: false}})
}

func (s *Store) MarkRead(ctx context.Context, id, recipientID string) (*Notification, error) {
	var n Notification
	err := s.notifications.FindOneAndUpdate(ctx,
		bson.D{{Key: "_id", Value: id}, {Key: "recipient_id", Value: recipientID}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "read", Value: true}}}},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&n)
	if mongox.IsNotFound(err) {
		return nil, ErrNotFound
	}
	return &n, err
}

func (s *Store) Subscribe(ctx context.Context, sub *Subscription) error {
	_, err := s.subscriptions.InsertOne(ctx, sub)
	if mongox.IsDuplicate(err) {
		return ErrExists
	}
	return err
}

func (s *Store) Subscription(ctx context.Context, userID, topic string) (*Subscription, error) {
	var sub Subscription
	err := s.subscriptions.FindOne(ctx, bson.D{{Key: "user_id", Value: userID}, {Key: "topic", Value: topic}}).Decode(&sub)
	if mongox.IsNotFound(err) {
		return nil, ErrNotFound
	}
	return &sub, err
}

func (s *Store) CountSubscriptions(ctx context.Context, userID string) (int64, error) {
	return s.subscriptions.CountDocuments(ctx, bson.D{{Key: "user_id", Value: userID}})
}

func (s *Store) ListSubscriptions(ctx context.Context, userID string) ([]Subscription, error) {
	cur, err := s.subscriptions.Find(ctx, bson.D{{Key: "user_id", Value: userID}},
		options.Find().SetSort(bson.D{{Key: "created_at", Value: 1}}).SetLimit(100))
	if err != nil {
		return nil, err
	}
	out := []Subscription{}
	return out, cur.All(ctx, &out)
}

func (s *Store) Unsubscribe(ctx context.Context, id, userID string) error {
	res, err := s.subscriptions.DeleteOne(ctx, bson.D{{Key: "_id", Value: id}, {Key: "user_id", Value: userID}})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) Subscribers(ctx context.Context, topic string, limit int64) ([]string, error) {
	cur, err := s.subscriptions.Find(ctx, bson.D{{Key: "topic", Value: topic}},
		options.Find().SetProjection(bson.D{{Key: "user_id", Value: 1}}).SetLimit(limit))
	if err != nil {
		return nil, err
	}
	var rows []struct {
		UserID string `bson:"user_id"`
	}
	if err := cur.All(ctx, &rows); err != nil {
		return nil, err
	}
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.UserID)
	}
	return out, nil
}
