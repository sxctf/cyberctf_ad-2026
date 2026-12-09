package service

import (
	"context"
	"errors"
	"regexp"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	resultsv1 "nii-portal/gen/go/nii/results/v1"
	"nii-portal/pkg/events"
	"nii-portal/pkg/identity"
	"nii-portal/pkg/ids"
	"nii-portal/pkg/page"
	"nii-portal/pkg/server"
	"nii-portal/pkg/tz"
	"nii-portal/pkg/validate"
	"nii-portal/services/results/internal/filter"
	"nii-portal/services/results/internal/store"
)

const (
	maxTags         = 16
	maxMeasurements = 64
	maxSampleCount  = 1_000_000
	maxMeasureAbs   = 1e15
)

var tagRe = regexp.MustCompile(`^[a-z0-9_-]{1,32}$`)

var (
	visPublic   = int32(resultsv1.Visibility_VISIBILITY_PUBLIC)
	visPrivate  = int32(resultsv1.Visibility_VISIBILITY_PRIVATE)
	stCompleted = resultsv1.ExperimentStatus_EXPERIMENT_STATUS_COMPLETED
)

func scope(id identity.Identity) bson.D {
	return bson.D{{Key: "$or", Value: bson.A{
		bson.D{{Key: "visibility", Value: visPublic}},
		bson.D{{Key: "owner_id", Value: id.UserID}},
	}}}
}

func withScope(id identity.Identity, f bson.D) bson.D {
	if len(f) == 0 {
		return scope(id)
	}
	return bson.D{{Key: "$and", Value: bson.A{scope(id), f}}}
}

func (s *Service) CreateExperiment(ctx context.Context, req *resultsv1.CreateExperimentRequest) (*resultsv1.Experiment, error) {
	id, err := identity.Require(ctx)
	if err != nil {
		return nil, err
	}
	if err := validate.Text("title", req.GetTitle(), 1, 128); err != nil {
		return nil, err
	}
	if err := validate.Text("summary", req.GetSummary(), 0, 2048); err != nil {
		return nil, err
	}
	if err := validate.Text("notes", req.GetNotes(), 0, 4096); err != nil {
		return nil, err
	}
	idemKey := req.GetIdempotencyKey()
	if idemKey != "" {
		if err := validate.Text("idempotency_key", idemKey, 1, 128); err != nil {
			return nil, err
		}
		if cached, ok := s.idem.Lookup(id.UserID, idemKey); ok {
			return cached, nil
		}
	}
	if req.GetLabId() != "" {
		if _, err := s.lab(ctx, req.GetLabId()); err != nil {
			return nil, err
		}
	}
	vis := int32(req.GetVisibility())
	switch vis {
	case 0:
		vis = visPrivate
	case visPublic, visPrivate:
	default:
		return nil, status.Error(codes.InvalidArgument, "visibility: PUBLIC or PRIVATE")
	}
	if len(req.GetTags()) > maxTags {
		return nil, status.Errorf(codes.InvalidArgument, "tags: up to %d", maxTags)
	}
	tags := make([]string, 0, len(req.GetTags()))
	for _, t := range req.GetTags() {
		if !tagRe.MatchString(t) {
			return nil, status.Error(codes.InvalidArgument, "tags: each must match ^[a-z0-9_-]{1,32}$")
		}
		tags = append(tags, t)
	}
	if req.GetSampleCount() < 0 || req.GetSampleCount() > maxSampleCount {
		return nil, status.Errorf(codes.InvalidArgument, "sample_count: 0..%d", maxSampleCount)
	}
	now := s.now().UTC().Truncate(time.Millisecond)
	e := &store.Experiment{
		ID: ids.New(), OwnerID: id.UserID, OwnerUsername: id.Username,
		Title: req.GetTitle(), LabID: req.GetLabId(),
		Status:     int32(resultsv1.ExperimentStatus_EXPERIMENT_STATUS_PLANNED),
		Visibility: vis, Tags: tags, SampleCount: req.GetSampleCount(),
		Summary: req.GetSummary(), Measurements: []store.Measurement{}, Notes: req.GetNotes(),
		CreatedAt: now, UpdatedAt: now,
	}
	if err := s.store.CreateExperiment(ctx, e); err != nil {
		return nil, server.Internal(s.log, "create experiment", err)
	}
	resp := experimentToProto(e, s.labNames(ctx))
	if idemKey != "" {
		s.idem.Store(id.UserID, idemKey, resp)
	}
	return resp, nil
}

func (s *Service) GetExperiment(ctx context.Context, req *resultsv1.GetExperimentRequest) (*resultsv1.Experiment, error) {
	id, err := identity.Require(ctx)
	if err != nil {
		return nil, err
	}
	notFound := status.Error(codes.NotFound, "experiment not found")

	if req.GetExperimentId() == "" && req.GetIdempotencyKey() != "" {
		if err := validate.Text("idempotency_key", req.GetIdempotencyKey(), 1, 128); err != nil {
			return nil, err
		}
		if exp, ok := s.idem.Resolve(id.UserID, req.GetIdempotencyKey()); ok {
			return exp, nil
		}
		return nil, notFound
	}
	if !ids.Valid(req.GetExperimentId()) {
		return nil, notFound
	}
	e, err := s.store.FindExperiment(ctx, withScope(id, bson.D{{Key: "_id", Value: req.GetExperimentId()}}))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, notFound
		}
		return nil, server.Internal(s.log, "get experiment", err)
	}
	return experimentToProto(e, s.labNames(ctx)), nil
}

func (s *Service) UpdateExperiment(ctx context.Context, req *resultsv1.UpdateExperimentRequest) (*resultsv1.Experiment, error) {
	id, err := identity.Require(ctx)
	if err != nil {
		return nil, err
	}
	notFound := status.Error(codes.NotFound, "experiment not found")
	if !ids.Valid(req.GetExperimentId()) {
		return nil, notFound
	}
	cur, err := s.store.FindExperiment(ctx, bson.D{{Key: "_id", Value: req.GetExperimentId()}, {Key: "owner_id", Value: id.UserID}})
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, notFound
		}
		return nil, server.Internal(s.log, "get experiment", err)
	}

	set := bson.D{{Key: "updated_at", Value: s.now().UTC().Truncate(time.Millisecond)}}
	if st := req.GetStatus(); st != resultsv1.ExperimentStatus_EXPERIMENT_STATUS_UNSPECIFIED {
		if _, ok := resultsv1.ExperimentStatus_name[int32(st)]; !ok {
			return nil, status.Error(codes.InvalidArgument, "status: unknown value")
		}
		set = append(set, bson.E{Key: "status", Value: int32(st)})
	}
	if req.GetSummary() != "" {
		if err := validate.Text("summary", req.GetSummary(), 1, 2048); err != nil {
			return nil, err
		}
		set = append(set, bson.E{Key: "summary", Value: req.GetSummary()})
	}
	if len(cur.Measurements)+len(req.GetAddMeasurements()) > maxMeasurements {
		return nil, status.Errorf(codes.InvalidArgument, "measurements: up to %d in total", maxMeasurements)
	}
	push := make([]store.Measurement, 0, len(req.GetAddMeasurements()))
	for _, m := range req.GetAddMeasurements() {
		if err := validate.Text("measurement.name", m.GetName(), 1, 64); err != nil {
			return nil, err
		}
		if err := validate.Text("measurement.unit", m.GetUnit(), 0, 16); err != nil {
			return nil, err
		}
		if err := validate.Finite("measurement.value", m.GetValue(), maxMeasureAbs); err != nil {
			return nil, err
		}
		push = append(push, store.Measurement{Name: m.GetName(), Value: m.GetValue(), Unit: m.GetUnit()})
	}

	e, err := s.store.UpdateExperiment(ctx, cur.ID, id.UserID, set, push)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, notFound
		}
		return nil, server.Internal(s.log, "update experiment", err)
	}
	if e.Status == int32(stCompleted) && cur.Status != int32(stCompleted) {
		s.publishCompleted(e)
	}
	return experimentToProto(e, s.labNames(ctx)), nil
}

func (s *Service) ListMyExperiments(ctx context.Context, req *resultsv1.ListMyExperimentsRequest) (*resultsv1.ListExperimentsResponse, error) {
	id, err := identity.Require(ctx)
	if err != nil {
		return nil, err
	}
	limit, offset := page.Clamp(req.GetLimit(), req.GetOffset())
	list, err := s.store.FindExperiments(ctx, bson.D{{Key: "owner_id", Value: id.UserID}}, limit, offset)
	if err != nil {
		return nil, server.Internal(s.log, "list experiments", err)
	}
	return experimentsToProto(list, s.labNames(ctx)), nil
}

func (s *Service) SearchExperiments(ctx context.Context, req *resultsv1.SearchExperimentsRequest) (*resultsv1.ListExperimentsResponse, error) {
	id, err := identity.Require(ctx)
	if err != nil {
		return nil, err
	}
	var params map[string]any
	if req.GetFilter() != nil {
		params = req.GetFilter().AsMap()
	}

	final, err := s.filters.BuildSearch(filter.Scope{OwnerID: id.UserID, PublicVisibility: visPublic}, params)
	if err != nil {
		if errors.Is(err, filter.ErrInvalid) {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		return nil, server.Internal(s.log, "build filter", err)
	}
	limit, offset := page.Clamp(req.GetLimit(), req.GetOffset())
	list, err := s.store.FindExperiments(ctx, final, limit, offset)
	if err != nil {
		return nil, server.Internal(s.log, "search experiments", err)
	}
	return experimentsToProto(list, s.labNames(ctx)), nil
}

func (s *Service) publishCompleted(e *store.Experiment) {
	topic := ""
	if e.Visibility == visPublic && e.LabID != "" {
		topic = events.LabTopic(e.LabID)
	}
	s.notify.Publish(events.ExperimentCompleted, topic, e.OwnerID, events.Experiment{
		ExperimentID: e.ID, LabID: e.LabID, Title: e.Title, OwnerUsername: e.OwnerUsername,
	})
}

func experimentToProto(e *store.Experiment, names map[string]string) *resultsv1.Experiment {
	ms := make([]*resultsv1.Measurement, 0, len(e.Measurements))
	for _, m := range e.Measurements {
		ms = append(ms, &resultsv1.Measurement{Name: m.Name, Value: m.Value, Unit: m.Unit})
	}
	return &resultsv1.Experiment{
		Id: e.ID, OwnerId: e.OwnerID, OwnerUsername: e.OwnerUsername,
		Title: e.Title, LabId: e.LabID, LabName: names[e.LabID],
		Status: resultsv1.ExperimentStatus(e.Status), Visibility: resultsv1.Visibility(e.Visibility),
		Tags: e.Tags, SampleCount: e.SampleCount, Summary: e.Summary,
		Measurements: ms, Notes: e.Notes,
		CreatedAt: tz.FmtRFC3339(e.CreatedAt), UpdatedAt: tz.FmtRFC3339(e.UpdatedAt),
	}
}

func experimentsToProto(list []store.Experiment, names map[string]string) *resultsv1.ListExperimentsResponse {
	out := &resultsv1.ListExperimentsResponse{Experiments: make([]*resultsv1.Experiment, 0, len(list))}
	for i := range list {
		out.Experiments = append(out.Experiments, experimentToProto(&list[i], names))
	}
	return out
}
