package mongox

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
	"go.mongodb.org/mongo-driver/x/mongo/driver/connstring"
)

const DefaultDB = "nii"

func Connect(ctx context.Context, log *slog.Logger, uri string) (*mongo.Client, *mongo.Database, error) {
	cs, err := connstring.ParseAndValidate(uri)
	if err != nil {
		return nil, nil, fmt.Errorf("parse MONGO_URI: %w", err)
	}
	dbName := cs.Database
	if dbName == "" {
		dbName = DefaultDB
	}
	opts := options.Client().ApplyURI(uri).
		SetServerSelectionTimeout(5 * time.Second).
		SetConnectTimeout(5 * time.Second).
		SetAppName("nii-portal")
	client, err := mongo.Connect(ctx, opts)
	if err != nil {
		return nil, nil, fmt.Errorf("mongo connect: %w", err)
	}
	for attempt := 1; ; attempt++ {
		pctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		err = client.Ping(pctx, readpref.Primary())
		cancel()
		if err == nil {
			break
		}
		if ctx.Err() != nil {
			_ = client.Disconnect(context.Background())
			return nil, nil, errors.Join(ctx.Err(), err)
		}
		log.Warn("mongo not ready, retrying", "attempt", attempt, "err", err)
		select {
		case <-ctx.Done():
		case <-time.After(2 * time.Second):
		}
	}
	return client, client.Database(dbName), nil
}

func WatchHealth(ctx context.Context, client *mongo.Client, every time.Duration, setServing func(bool)) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			pctx, cancel := context.WithTimeout(ctx, 3*time.Second)
			err := client.Ping(pctx, readpref.Primary())
			cancel()
			setServing(err == nil)
		}
	}
}

func IsDuplicate(err error) bool { return mongo.IsDuplicateKeyError(err) }

func IsNotFound(err error) bool { return errors.Is(err, mongo.ErrNoDocuments) }
