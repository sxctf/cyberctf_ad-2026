package service

import (
	"context"
	"errors"
	"log/slog"
	"regexp"
	"time"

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
	"nii-portal/services/results/internal/idem"
	"nii-portal/services/results/internal/notify"
	"nii-portal/services/results/internal/store"
)

const (
	maxBookingDuration  = 24 * time.Hour
	maxBookingAhead     = 365 * 24 * time.Hour
	maxBookingPast      = 24 * time.Hour
	maxScheduleWindow   = 31 * 24 * time.Hour
	maxActiveBookings   = 50
	bookingActive       = int32(resultsv1.BookingStatus_BOOKING_STATUS_ACTIVE)
	bookingCancelled    = int32(resultsv1.BookingStatus_BOOKING_STATUS_CANCELLED)
	maxLabCapacity      = 100
	maxEquipment        = 32
	defaultLabCapacity  = 1
	labIDPatternExplain = "^[a-z0-9-]{3,48}$"
)

var labIDRe = regexp.MustCompile(labIDPatternExplain)

type Service struct {
	resultsv1.UnimplementedLabServiceServer
	resultsv1.UnimplementedLabAdminServiceServer
	resultsv1.UnimplementedExperimentServiceServer

	store   *store.Store
	filters filter.FilterBuilder
	idem    *idem.Cache
	notify  notify.Publisher
	log     *slog.Logger
	now     func() time.Time
}

func New(st *store.Store, fb filter.FilterBuilder, ic *idem.Cache, pub notify.Publisher, log *slog.Logger) *Service {
	return &Service{store: st, filters: fb, idem: ic, notify: pub, log: log, now: time.Now}
}

var DefaultLabs = []store.Lab{
	{ID: "spectro-1", Name: "Spectroscopy Laboratory", Building: "Block A, room 214", Capacity: 2,
		Equipment: []string{"FTIR spectrometer", "Raman microscope"}, Description: "Optical and vibrational spectroscopy."},
	{ID: "cryo-1", Name: "Cryogenics Laboratory", Building: "Block B, basement", Capacity: 1,
		Equipment: []string{"4K cryostat", "Dewar vessels"}, Description: "Measurements at ultra-low temperatures."},
	{ID: "robotics-1", Name: "Robotics Laboratory", Building: "Block V, room 105", Capacity: 3,
		Equipment: []string{"TurtleBot3", "OpenCR", "LDS-02 lidar"}, Description: "Mobile robots and embedded systems."},
	{ID: "hpc-1", Name: "Compute Cluster", Building: "Data Center", Capacity: 4,
		Equipment: []string{"GPU nodes", "Parallel FS"}, Description: "Simulation and experiment data processing."},
	{ID: "chem-1", Name: "Analytical Chemistry Laboratory", Building: "Block A, room 118", Capacity: 2,
		Equipment: []string{"Chromatograph", "Mass spectrometer"}, Description: "Qualitative and quantitative sample analysis."},
}

func (s *Service) ListLabs(ctx context.Context, _ *resultsv1.ListLabsRequest) (*resultsv1.ListLabsResponse, error) {
	labs, err := s.store.ListLabs(ctx)
	if err != nil {
		return nil, server.Internal(s.log, "list labs", err)
	}
	out := make([]*resultsv1.Lab, 0, len(labs))
	for i := range labs {
		out = append(out, labToProto(&labs[i]))
	}
	return &resultsv1.ListLabsResponse{Labs: out}, nil
}

func (s *Service) GetLab(ctx context.Context, req *resultsv1.GetLabRequest) (*resultsv1.Lab, error) {
	l, err := s.lab(ctx, req.GetLabId())
	if err != nil {
		return nil, err
	}
	return labToProto(l), nil
}

func (s *Service) GetLabSchedule(ctx context.Context, req *resultsv1.GetLabScheduleRequest) (*resultsv1.GetLabScheduleResponse, error) {
	if _, err := s.lab(ctx, req.GetLabId()); err != nil {
		return nil, err
	}
	now := s.now().UTC()
	from, to := now.Add(-24*time.Hour), now.Add(14*24*time.Hour)
	var err error
	if req.GetFrom() != "" {
		if from, err = validate.TimeString("from", req.GetFrom()); err != nil {
			return nil, err
		}
	}
	if req.GetTo() != "" {
		if to, err = validate.TimeString("to", req.GetTo()); err != nil {
			return nil, err
		}
	}
	if !to.After(from) || to.Sub(from) > maxScheduleWindow {
		return nil, status.Error(codes.InvalidArgument, "window: to > from, at most 31 days")
	}
	busy, err := s.store.BusyIntervals(ctx, req.GetLabId(), bookingActive, from, to)
	if err != nil {
		return nil, server.Internal(s.log, "schedule", err)
	}

	callerID := ""
	if caller, ok := identity.FromIncoming(ctx); ok {
		callerID = caller.UserID
	}
	resp := &resultsv1.GetLabScheduleResponse{LabId: req.GetLabId()}
	for _, b := range busy {
		resp.Busy = append(resp.Busy, &resultsv1.BusySlot{
			StartTime: tz.FmtMinute(b.Start),
			EndTime:   tz.FmtMinute(b.End),
			Mine:      callerID != "" && b.OwnerID == callerID,
		})
	}
	return resp, nil
}

func (s *Service) CreateBooking(ctx context.Context, req *resultsv1.CreateBookingRequest) (*resultsv1.Booking, error) {
	id, err := identity.Require(ctx)
	if err != nil {
		return nil, err
	}
	lab, err := s.lab(ctx, req.GetLabId())
	if err != nil {
		return nil, err
	}
	start, err := validate.TimeString("start_time", req.GetStartTime())
	if err != nil {
		return nil, err
	}
	end, err := validate.TimeString("end_time", req.GetEndTime())
	if err != nil {
		return nil, err
	}
	now := s.now().UTC()
	switch {
	case !end.After(start):
		return nil, status.Error(codes.InvalidArgument, "end_time must be after start_time")
	case end.Sub(start) > maxBookingDuration:
		return nil, status.Error(codes.InvalidArgument, "booking is limited to 24 hours")
	case start.Before(now.Add(-maxBookingPast)) || start.After(now.Add(maxBookingAhead)):
		return nil, status.Error(codes.InvalidArgument, "start_time: from 1 day ago up to 1 year ahead")
	}
	if err := validate.Text("purpose", req.GetPurpose(), 0, 256); err != nil {
		return nil, err
	}
	if err := validate.Text("access_note", req.GetAccessNote(), 0, 512); err != nil {
		return nil, err
	}
	b := &store.Booking{
		ID: ids.New(), LabID: lab.ID, OwnerID: id.UserID, OwnerUsername: id.Username,
		Start: start, End: end, Purpose: req.GetPurpose(), AccessNote: req.GetAccessNote(),
		Status: bookingActive, CreatedAt: now.Truncate(time.Millisecond),
	}
	switch err := s.store.CreateBooking(ctx, b, max(lab.Capacity, 1), bookingActive, maxActiveBookings); {
	case errors.Is(err, store.ErrNoSlot):
		return nil, status.Error(codes.FailedPrecondition, "lab is fully booked for this interval")
	case errors.Is(err, store.ErrQuota):
		return nil, status.Error(codes.ResourceExhausted, "too many active bookings")
	case err != nil:
		return nil, server.Internal(s.log, "create booking", err)
	}
	s.publishBooking(events.BookingCreated, b, lab)
	return bookingToProto(b, s.labNames(ctx)), nil
}

func (s *Service) ListMyBookings(ctx context.Context, req *resultsv1.ListMyBookingsRequest) (*resultsv1.ListBookingsResponse, error) {
	id, err := identity.Require(ctx)
	if err != nil {
		return nil, err
	}
	limit, offset := page.Clamp(req.GetLimit(), req.GetOffset())
	list, err := s.store.ListBookingsByOwner(ctx, id.UserID, limit, offset)
	if err != nil {
		return nil, server.Internal(s.log, "list bookings", err)
	}
	return bookingsToProto(list, s.labNames(ctx)), nil
}

func (s *Service) GetBooking(ctx context.Context, req *resultsv1.GetBookingRequest) (*resultsv1.Booking, error) {
	id, err := identity.Require(ctx)
	if err != nil {
		return nil, err
	}
	if !ids.Valid(req.GetBookingId()) {
		return nil, status.Error(codes.NotFound, "booking not found")
	}
	b, err := s.store.GetBooking(ctx, req.GetBookingId(), id.UserID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "booking not found")
		}
		return nil, server.Internal(s.log, "get booking", err)
	}
	return bookingToProto(b, s.labNames(ctx)), nil
}

func (s *Service) CancelBooking(ctx context.Context, req *resultsv1.CancelBookingRequest) (*resultsv1.Booking, error) {
	id, err := identity.Require(ctx)
	if err != nil {
		return nil, err
	}
	if !ids.Valid(req.GetBookingId()) {
		return nil, status.Error(codes.NotFound, "booking not found")
	}
	b, err := s.store.CancelBooking(ctx, req.GetBookingId(), id.UserID, bookingActive, bookingCancelled)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "active booking not found")
		}
		return nil, server.Internal(s.log, "cancel booking", err)
	}
	if lab, err := s.store.GetLab(ctx, b.LabID); err == nil {
		s.publishBooking(events.BookingCancelled, b, lab)
	}
	return bookingToProto(b, s.labNames(ctx)), nil
}

func (s *Service) CreateLab(ctx context.Context, req *resultsv1.CreateLabRequest) (*resultsv1.Lab, error) {
	l := req.GetLab()
	if l == nil {
		return nil, status.Error(codes.InvalidArgument, "lab is required")
	}
	if !labIDRe.MatchString(l.GetId()) {
		return nil, status.Error(codes.InvalidArgument, "lab.id must match "+labIDPatternExplain)
	}
	for _, c := range []struct {
		f        string
		v        string
		min, max int
	}{{"lab.name", l.GetName(), 1, 128}, {"lab.building", l.GetBuilding(), 0, 128}, {"lab.description", l.GetDescription(), 0, 1024}} {
		if err := validate.Text(c.f, c.v, c.min, c.max); err != nil {
			return nil, err
		}
	}
	capacity := l.GetCapacity()
	if capacity == 0 {
		capacity = defaultLabCapacity
	}
	if capacity < 1 || capacity > maxLabCapacity {
		return nil, status.Errorf(codes.InvalidArgument, "lab.capacity: 1..%d", maxLabCapacity)
	}
	if len(l.GetEquipment()) > maxEquipment {
		return nil, status.Errorf(codes.InvalidArgument, "lab.equipment: up to %d items", maxEquipment)
	}
	for _, e := range l.GetEquipment() {
		if err := validate.Text("lab.equipment", e, 1, 64); err != nil {
			return nil, err
		}
	}
	doc := &store.Lab{ID: l.GetId(), Name: l.GetName(), Building: l.GetBuilding(), Capacity: capacity,
		Equipment: append([]string{}, l.GetEquipment()...), Description: l.GetDescription()}
	if err := s.store.CreateLab(ctx, doc); err != nil {
		if errors.Is(err, store.ErrExists) {
			return nil, status.Error(codes.AlreadyExists, "lab already exists")
		}
		return nil, server.Internal(s.log, "create lab", err)
	}
	return labToProto(doc), nil
}

func (s *Service) ListAllBookings(ctx context.Context, req *resultsv1.ListAllBookingsRequest) (*resultsv1.ListBookingsResponse, error) {
	if req.GetLabId() != "" && !labIDRe.MatchString(req.GetLabId()) {
		return nil, status.Error(codes.InvalidArgument, "lab_id must match "+labIDPatternExplain)
	}
	limit, offset := page.Clamp(req.GetLimit(), req.GetOffset())
	list, err := s.store.ListAllBookings(ctx, req.GetLabId(), limit, offset)
	if err != nil {
		return nil, server.Internal(s.log, "list all bookings", err)
	}
	return bookingsToProto(list, s.labNames(ctx)), nil
}

func (s *Service) lab(ctx context.Context, id string) (*store.Lab, error) {
	if !labIDRe.MatchString(id) {
		return nil, status.Error(codes.NotFound, "lab not found")
	}
	l, err := s.store.GetLab(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "lab not found")
		}
		return nil, server.Internal(s.log, "get lab", err)
	}
	return l, nil
}

func (s *Service) publishBooking(event string, b *store.Booking, lab *store.Lab) {
	s.notify.Publish(event, events.LabTopic(lab.ID), b.OwnerID, events.Booking{
		BookingID: b.ID, LabID: lab.ID, LabName: lab.Name,
		StartTime: b.Start, EndTime: b.End, OwnerUsername: b.OwnerUsername,
	})
}

func labToProto(l *store.Lab) *resultsv1.Lab {
	return &resultsv1.Lab{Id: l.ID, Name: l.Name, Building: l.Building, Capacity: l.Capacity,
		Equipment: l.Equipment, Description: l.Description}
}

func (s *Service) labNames(ctx context.Context) map[string]string {
	m := map[string]string{}
	labs, err := s.store.ListLabs(ctx)
	if err != nil {
		s.log.Warn("load lab names", "err", err)
		return m
	}
	for i := range labs {
		m[labs[i].ID] = labs[i].Name
	}
	return m
}

func bookingToProto(b *store.Booking, names map[string]string) *resultsv1.Booking {
	return &resultsv1.Booking{
		Id: b.ID, LabId: b.LabID, LabName: names[b.LabID], OwnerId: b.OwnerID, OwnerUsername: b.OwnerUsername,
		StartTime: tz.FmtMinute(b.Start), EndTime: tz.FmtMinute(b.End),
		Purpose: b.Purpose, AccessNote: b.AccessNote,
		Status: resultsv1.BookingStatus(b.Status), CreatedAt: tz.FmtMinute(b.CreatedAt),
	}
}

func bookingsToProto(list []store.Booking, names map[string]string) *resultsv1.ListBookingsResponse {
	out := &resultsv1.ListBookingsResponse{Bookings: make([]*resultsv1.Booking, 0, len(list))}
	for i := range list {
		out.Bookings = append(out.Bookings, bookingToProto(&list[i], names))
	}
	return out
}
