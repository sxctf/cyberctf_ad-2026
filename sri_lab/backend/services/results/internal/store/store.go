package store

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"nii-portal/pkg/mongox"
)

var (
	ErrNotFound = errors.New("not found")
	ErrExists   = errors.New("already exists")
	ErrNoSlot   = errors.New("lab is fully booked for this interval")
	ErrQuota    = errors.New("too many active bookings")
)

type Lab struct {
	ID          string   `bson:"_id"`
	Name        string   `bson:"name"`
	Building    string   `bson:"building"`
	Capacity    int32    `bson:"capacity"`
	Equipment   []string `bson:"equipment"`
	Description string   `bson:"description"`
}

type Booking struct {
	ID            string    `bson:"_id"`
	LabID         string    `bson:"lab_id"`
	OwnerID       string    `bson:"owner_id"`
	OwnerUsername string    `bson:"owner_username"`
	Start         time.Time `bson:"start_time"`
	End           time.Time `bson:"end_time"`
	Purpose       string    `bson:"purpose"`
	AccessNote    string    `bson:"access_note"`
	Status        int32     `bson:"status"`
	CreatedAt     time.Time `bson:"created_at"`
}

type Measurement struct {
	Name  string  `bson:"name"`
	Value float64 `bson:"value"`
	Unit  string  `bson:"unit"`
}

type Experiment struct {
	ID            string        `bson:"_id"`
	OwnerID       string        `bson:"owner_id"`
	OwnerUsername string        `bson:"owner_username"`
	Title         string        `bson:"title"`
	LabID         string        `bson:"lab_id"`
	Status        int32         `bson:"status"`
	Visibility    int32         `bson:"visibility"`
	Tags          []string      `bson:"tags"`
	SampleCount   int32         `bson:"sample_count"`
	Summary       string        `bson:"summary"`
	Measurements  []Measurement `bson:"measurements"`
	Notes         string        `bson:"notes"`
	CreatedAt     time.Time     `bson:"created_at"`
	UpdatedAt     time.Time     `bson:"updated_at"`
}

type Store struct {
	labs        *mongo.Collection
	bookings    *mongo.Collection
	experiments *mongo.Collection

	bookingMu sync.Mutex
}

func New(ctx context.Context, db *mongo.Database) (*Store, error) {
	s := &Store{
		labs:        db.Collection("labs"),
		bookings:    db.Collection("bookings"),
		experiments: db.Collection("experiments"),
	}
	idx := []struct {
		c *mongo.Collection
		m []mongo.IndexModel
	}{
		{s.bookings, []mongo.IndexModel{
			{Keys: bson.D{{Key: "lab_id", Value: 1}, {Key: "status", Value: 1}, {Key: "start_time", Value: 1}}},
			{Keys: bson.D{{Key: "owner_id", Value: 1}, {Key: "created_at", Value: -1}}},
		}},
		{s.experiments, []mongo.IndexModel{
			{Keys: bson.D{{Key: "owner_id", Value: 1}, {Key: "created_at", Value: -1}}},
			{Keys: bson.D{{Key: "visibility", Value: 1}, {Key: "created_at", Value: -1}}},
			{Keys: bson.D{{Key: "tags", Value: 1}}},
		}},
	}
	for _, x := range idx {
		if _, err := x.c.Indexes().CreateMany(ctx, x.m); err != nil {
			return nil, fmt.Errorf("create indexes %s: %w", x.c.Name(), err)
		}
	}
	return s, nil
}

func (s *Store) SeedLabs(ctx context.Context, labs []Lab) error {
	for _, l := range labs {
		_, err := s.labs.UpdateOne(ctx, bson.D{{Key: "_id", Value: l.ID}},
			bson.D{{Key: "$setOnInsert", Value: l}}, options.Update().SetUpsert(true))
		if err != nil {
			return fmt.Errorf("seed lab %s: %w", l.ID, err)
		}
	}
	return nil
}

func (s *Store) ListLabs(ctx context.Context) ([]Lab, error) {
	return findAll[Lab](ctx, s.labs, bson.D{}, options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}).SetLimit(500))
}

func (s *Store) GetLab(ctx context.Context, id string) (*Lab, error) {
	return findOne[Lab](ctx, s.labs, bson.D{{Key: "_id", Value: id}})
}

func (s *Store) CreateLab(ctx context.Context, l *Lab) error {
	_, err := s.labs.InsertOne(ctx, l)
	if mongox.IsDuplicate(err) {
		return ErrExists
	}
	return err
}

func (s *Store) CreateBooking(ctx context.Context, b *Booking, capacity int32, activeStatus int32, maxActivePerUser int64) error {
	s.bookingMu.Lock()
	defer s.bookingMu.Unlock()

	active, err := s.bookings.CountDocuments(ctx, bson.D{
		{Key: "owner_id", Value: b.OwnerID},
		{Key: "status", Value: activeStatus},
		{Key: "end_time", Value: bson.D{{Key: "$gt", Value: time.Now()}}},
	})
	if err != nil {
		return err
	}
	if active >= maxActivePerUser {
		return ErrQuota
	}
	overlapping, err := s.bookings.CountDocuments(ctx, overlap(b.LabID, activeStatus, b.Start, b.End))
	if err != nil {
		return err
	}
	if overlapping >= int64(capacity) {
		return ErrNoSlot
	}
	_, err = s.bookings.InsertOne(ctx, b)
	return err
}

func (s *Store) GetBooking(ctx context.Context, id, ownerID string) (*Booking, error) {
	return findOne[Booking](ctx, s.bookings, bson.D{{Key: "_id", Value: id}, {Key: "owner_id", Value: ownerID}})
}

func (s *Store) ListBookingsByOwner(ctx context.Context, ownerID string, limit, offset int64) ([]Booking, error) {
	return findAll[Booking](ctx, s.bookings, bson.D{{Key: "owner_id", Value: ownerID}}, page(limit, offset, "created_at"))
}

func (s *Store) ListAllBookings(ctx context.Context, labID string, limit, offset int64) ([]Booking, error) {
	f := bson.D{}
	if labID != "" {
		f = append(f, bson.E{Key: "lab_id", Value: labID})
	}
	return findAll[Booking](ctx, s.bookings, f, page(limit, offset, "created_at"))
}

func (s *Store) CancelBooking(ctx context.Context, id, ownerID string, activeStatus, cancelledStatus int32) (*Booking, error) {
	var b Booking
	err := s.bookings.FindOneAndUpdate(ctx,
		bson.D{{Key: "_id", Value: id}, {Key: "owner_id", Value: ownerID}, {Key: "status", Value: activeStatus}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "status", Value: cancelledStatus}}}},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&b)
	if mongox.IsNotFound(err) {
		return nil, ErrNotFound
	}
	return &b, err
}

func (s *Store) BusyIntervals(ctx context.Context, labID string, activeStatus int32, from, to time.Time) ([]Booking, error) {
	return findAll[Booking](ctx, s.bookings, overlap(labID, activeStatus, from, to),
		options.Find().SetSort(bson.D{{Key: "start_time", Value: 1}}).SetLimit(1000).
			SetProjection(bson.D{{Key: "start_time", Value: 1}, {Key: "end_time", Value: 1}, {Key: "owner_id", Value: 1}}))
}

func overlap(labID string, status int32, from, to time.Time) bson.D {
	return bson.D{
		{Key: "lab_id", Value: labID},
		{Key: "status", Value: status},
		{Key: "start_time", Value: bson.D{{Key: "$lt", Value: to}}},
		{Key: "end_time", Value: bson.D{{Key: "$gt", Value: from}}},
	}
}

func (s *Store) CreateExperiment(ctx context.Context, e *Experiment) error {
	_, err := s.experiments.InsertOne(ctx, e)
	return err
}

func (s *Store) FindExperiment(ctx context.Context, f bson.D) (*Experiment, error) {
	return findOne[Experiment](ctx, s.experiments, f)
}

func (s *Store) FindExperiments(ctx context.Context, f any, limit, offset int64) ([]Experiment, error) {
	return findAll[Experiment](ctx, s.experiments, f, page(limit, offset, "created_at"))
}

func (s *Store) UpdateExperiment(ctx context.Context, id, ownerID string, set bson.D, push []Measurement) (*Experiment, error) {
	upd := bson.D{{Key: "$set", Value: set}}
	if len(push) > 0 {
		upd = append(upd, bson.E{Key: "$push", Value: bson.D{{Key: "measurements", Value: bson.D{{Key: "$each", Value: push}}}}})
	}
	var e Experiment
	err := s.experiments.FindOneAndUpdate(ctx,
		bson.D{{Key: "_id", Value: id}, {Key: "owner_id", Value: ownerID}},
		upd, options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&e)
	if mongox.IsNotFound(err) {
		return nil, ErrNotFound
	}
	return &e, err
}

func page(limit, offset int64, sortField string) *options.FindOptions {
	return options.Find().
		SetSort(bson.D{{Key: sortField, Value: -1}, {Key: "_id", Value: 1}}).
		SetLimit(limit).SetSkip(offset).
		SetMaxTime(5 * time.Second)
}

func findOne[T any](ctx context.Context, c *mongo.Collection, f bson.D) (*T, error) {
	var v T
	if err := c.FindOne(ctx, f).Decode(&v); err != nil {
		if mongox.IsNotFound(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &v, nil
}

func findAll[T any](ctx context.Context, c *mongo.Collection, f any, opts *options.FindOptions) ([]T, error) {
	cur, err := c.Find(ctx, f, opts)
	if err != nil {
		return nil, err
	}
	out := []T{}
	if err := cur.All(ctx, &out); err != nil {
		return nil, err
	}
	return out, nil
}
