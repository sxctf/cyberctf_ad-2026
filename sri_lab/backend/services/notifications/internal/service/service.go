package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	notificationsv1 "nii-portal/gen/go/nii/notifications/v1"
	resultsv1 "nii-portal/gen/go/nii/results/v1"
	"nii-portal/pkg/events"
	"nii-portal/pkg/identity"
	"nii-portal/pkg/ids"
	"nii-portal/pkg/page"
	"nii-portal/pkg/server"
	"nii-portal/pkg/tz"
	"nii-portal/pkg/validate"
	"nii-portal/services/notifications/internal/payload"
	"nii-portal/services/notifications/internal/store"
)

const (
	maxSubscriptionsPerUser = 50
	maxFanout               = 10_000
	timeLayout              = "02 Jan 2006 15:04 UTC"
)

var topicRe = regexp.MustCompile(`^lab:[a-z0-9-]{1,48}$`)

type Service struct {
	notificationsv1.UnimplementedNotificationServiceServer
	notificationsv1.UnimplementedNotificationInternalServer

	store *store.Store
	codec payload.PayloadCodec
	labs  resultsv1.LabServiceClient
	log   *slog.Logger
	now   func() time.Time
}

func New(st *store.Store, codec payload.PayloadCodec, labs resultsv1.LabServiceClient, log *slog.Logger) *Service {
	return &Service{store: st, codec: codec, labs: labs, log: log, now: time.Now}
}

func (s *Service) ListNotifications(ctx context.Context, req *notificationsv1.ListNotificationsRequest) (*notificationsv1.ListNotificationsResponse, error) {
	id, err := identity.Require(ctx)
	if err != nil {
		return nil, err
	}
	limit, offset := page.Clamp(req.GetLimit(), req.GetOffset())
	list, err := s.store.List(ctx, id.UserID, req.GetTopic(), req.GetUnreadOnly(), limit, offset)
	if err != nil {
		return nil, server.Internal(s.log, "list notifications", err)
	}
	unread, err := s.store.CountUnread(ctx, id.UserID)
	if err != nil {
		return nil, server.Internal(s.log, "count unread", err)
	}
	resp := &notificationsv1.ListNotificationsResponse{
		Notifications: make([]*notificationsv1.Notification, 0, len(list)),
		UnreadCount:   int32(min(unread, int64(1<<31-1))),
	}
	cache := map[string]string{}
	for i := range list {
		n := toProto(&list[i])
		n.LabName = s.labName(ctx, list[i].Topic, cache)
		resp.Notifications = append(resp.Notifications, n)
	}
	return resp, nil
}

func (s *Service) MarkRead(ctx context.Context, req *notificationsv1.MarkReadRequest) (*notificationsv1.Notification, error) {
	id, err := identity.Require(ctx)
	if err != nil {
		return nil, err
	}
	notFound := status.Error(codes.NotFound, "notification not found")
	if !ids.Valid(req.GetNotificationId()) {
		return nil, notFound
	}
	n, err := s.store.MarkRead(ctx, req.GetNotificationId(), id.UserID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, notFound
		}
		return nil, server.Internal(s.log, "mark read", err)
	}
	return toProto(n), nil
}

func (s *Service) CreateReminder(ctx context.Context, req *notificationsv1.CreateReminderRequest) (*notificationsv1.Notification, error) {
	id, err := identity.Require(ctx)
	if err != nil {
		return nil, err
	}
	if err := validate.Text("title", req.GetTitle(), 1, 128); err != nil {
		return nil, err
	}
	if err := validate.Text("body", req.GetBody(), 0, 2048); err != nil {
		return nil, err
	}
	if req.GetTopic() != "" && !topicRe.MatchString(req.GetTopic()) {
		return nil, status.Error(codes.InvalidArgument, "topic must match ^lab:[a-z0-9-]{1,48}$")
	}
	now := s.now().UTC().Truncate(time.Millisecond)
	remindAt := now
	if req.GetRemindAt() != "" {
		if remindAt, err = validate.TimeString("remind_at", req.GetRemindAt()); err != nil {
			return nil, err
		}
	}
	n := &store.Notification{
		ID: ids.New(), RecipientID: id.UserID,
		Kind:  int32(notificationsv1.NotificationKind_NOTIFICATION_KIND_REMINDER),
		Title: req.GetTitle(), Body: req.GetBody(), Topic: req.GetTopic(), CreatedAt: now, RemindAt: &remindAt,
	}
	if err := s.store.Insert(ctx, n); err != nil {
		return nil, server.Internal(s.log, "create reminder", err)
	}
	return toProto(n), nil
}

func (s *Service) Subscribe(ctx context.Context, req *notificationsv1.SubscribeRequest) (*notificationsv1.Subscription, error) {
	id, err := identity.Require(ctx)
	if err != nil {
		return nil, err
	}
	if !topicRe.MatchString(req.GetTopic()) {
		return nil, status.Error(codes.InvalidArgument, "topic must match ^lab:[a-z0-9-]{1,48}$")
	}

	if sub, err := s.store.Subscription(ctx, id.UserID, req.GetTopic()); err == nil {
		return subToProto(sub), nil
	} else if !errors.Is(err, store.ErrNotFound) {
		return nil, server.Internal(s.log, "get subscription", err)
	}
	n, err := s.store.CountSubscriptions(ctx, id.UserID)
	if err != nil {
		return nil, server.Internal(s.log, "count subscriptions", err)
	}
	if n >= maxSubscriptionsPerUser {
		return nil, status.Errorf(codes.ResourceExhausted, "up to %d subscriptions", maxSubscriptionsPerUser)
	}
	sub := &store.Subscription{ID: ids.New(), UserID: id.UserID, Topic: req.GetTopic(), CreatedAt: s.now().UTC().Truncate(time.Millisecond)}
	if err := s.store.Subscribe(ctx, sub); err != nil {
		if errors.Is(err, store.ErrExists) {
			if cur, err := s.store.Subscription(ctx, id.UserID, req.GetTopic()); err == nil {
				return subToProto(cur), nil
			}
		}
		return nil, server.Internal(s.log, "subscribe", err)
	}
	return subToProto(sub), nil
}

func (s *Service) ListSubscriptions(ctx context.Context, _ *notificationsv1.ListSubscriptionsRequest) (*notificationsv1.ListSubscriptionsResponse, error) {
	id, err := identity.Require(ctx)
	if err != nil {
		return nil, err
	}
	list, err := s.store.ListSubscriptions(ctx, id.UserID)
	if err != nil {
		return nil, server.Internal(s.log, "list subscriptions", err)
	}
	resp := &notificationsv1.ListSubscriptionsResponse{}
	cache := map[string]string{}
	for i := range list {
		sub := subToProto(&list[i])
		sub.LabName = s.labName(ctx, list[i].Topic, cache)
		resp.Subscriptions = append(resp.Subscriptions, sub)
	}
	return resp, nil
}

func (s *Service) labName(ctx context.Context, topic string, cache map[string]string) string {
	if s.labs == nil {
		return ""
	}
	labID := strings.TrimPrefix(topic, "lab:")
	if labID == "" || labID == topic {
		return ""
	}
	if n, ok := cache[labID]; ok {
		return n
	}
	cctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	name := ""
	if lab, err := s.labs.GetLab(cctx, &resultsv1.GetLabRequest{LabId: labID}); err == nil {
		name = lab.GetName()
	} else {
		s.log.Warn("resolve lab name", "lab_id", labID, "err", err)
	}
	cache[labID] = name
	return name
}

func (s *Service) Unsubscribe(ctx context.Context, req *notificationsv1.UnsubscribeRequest) (*notificationsv1.UnsubscribeResponse, error) {
	id, err := identity.Require(ctx)
	if err != nil {
		return nil, err
	}
	notFound := status.Error(codes.NotFound, "subscription not found")
	if !ids.Valid(req.GetSubscriptionId()) {
		return nil, notFound
	}
	if err := s.store.Unsubscribe(ctx, req.GetSubscriptionId(), id.UserID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, notFound
		}
		return nil, server.Internal(s.log, "unsubscribe", err)
	}
	return &notificationsv1.UnsubscribeResponse{}, nil
}

func (s *Service) PreviewNotification(ctx context.Context, req *notificationsv1.PreviewNotificationRequest) (*notificationsv1.PreviewNotificationResponse, error) {
	if _, err := identity.Require(ctx); err != nil {
		return nil, err
	}
	ev, err := s.codec.Decode(req.GetEventType(), req.GetPayload())
	if err != nil {
		if errors.Is(err, payload.ErrInvalid) {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		return nil, server.Internal(s.log, "decode payload", err)
	}
	direct, _, err := render(ev)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	return &notificationsv1.PreviewNotificationResponse{Title: direct.title, Body: direct.body}, nil
}

func (s *Service) Publish(ctx context.Context, req *notificationsv1.PublishRequest) (*notificationsv1.PublishResponse, error) {
	if req.GetTopic() == "" && req.GetRecipientId() == "" {
		return nil, status.Error(codes.InvalidArgument, "topic or recipient_id is required")
	}
	if req.GetTopic() != "" && !topicRe.MatchString(req.GetTopic()) {
		return nil, status.Error(codes.InvalidArgument, "invalid topic")
	}
	if req.GetRecipientId() != "" && !ids.Valid(req.GetRecipientId()) {
		return nil, status.Error(codes.InvalidArgument, "invalid recipient_id")
	}
	ev, err := s.codec.Decode(req.GetEventType(), req.GetPayload())
	if err != nil {
		if errors.Is(err, payload.ErrInvalid) {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		return nil, server.Internal(s.log, "decode payload", err)
	}
	direct, broadcast, err := render(ev)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	now := s.now().UTC().Truncate(time.Millisecond)
	var batch []*store.Notification
	mk := func(recipient, topic string, m message) *store.Notification {
		return &store.Notification{ID: ids.New(), RecipientID: recipient, Kind: m.kind,
			Title: m.title, Body: m.body, Topic: topic, CreatedAt: now}
	}
	if req.GetRecipientId() != "" {
		batch = append(batch, mk(req.GetRecipientId(), "", direct))
	}
	if req.GetTopic() != "" {
		subs, err := s.store.Subscribers(ctx, req.GetTopic(), maxFanout)
		if err != nil {
			return nil, server.Internal(s.log, "subscribers", err)
		}
		for _, uid := range subs {
			if uid != req.GetRecipientId() {
				batch = append(batch, mk(uid, req.GetTopic(), broadcast))
			}
		}
	}
	if err := s.store.Insert(ctx, batch...); err != nil {
		return nil, server.Internal(s.log, "insert notifications", err)
	}
	return &notificationsv1.PublishResponse{Delivered: int32(len(batch))}, nil
}

type message struct {
	kind        int32
	title, body string
}

func render(ev *payload.Event) (direct, broadcast message, err error) {
	kBooking := int32(notificationsv1.NotificationKind_NOTIFICATION_KIND_BOOKING)
	kExp := int32(notificationsv1.NotificationKind_NOTIFICATION_KIND_EXPERIMENT)
	switch {
	case ev.Booking != nil:
		b := ev.Booking
		slot := fmt.Sprintf("%s — %s", b.StartTime.UTC().Format(timeLayout), b.EndTime.UTC().Format(timeLayout))
		if ev.Type == events.BookingCancelled {
			return message{kBooking, "Booking cancelled: " + b.LabName, slot},
				message{kBooking, "Slot freed: " + b.LabName, slot}, nil
		}
		return message{kBooking, "Booking confirmed: " + b.LabName, slot},
			message{kBooking, "New booking: " + b.LabName, slot + ", " + b.OwnerUsername}, nil
	case ev.Experiment != nil:
		e := ev.Experiment
		return message{kExp, "Experiment completed", e.Title},
			message{kExp, "Experiment results published", e.Title + " (" + e.OwnerUsername + ")"}, nil
	}
	return message{}, message{}, errors.New("empty event")
}

func toProto(n *store.Notification) *notificationsv1.Notification {
	p := &notificationsv1.Notification{
		Id: n.ID, Kind: notificationsv1.NotificationKind(n.Kind), Title: n.Title, Body: n.Body,
		Topic: n.Topic, Read: n.Read, CreatedAt: tz.FmtRFC3339(n.CreatedAt),
	}
	if n.RemindAt != nil {
		p.RemindAt = tz.FmtRFC3339(*n.RemindAt)
	}
	return p
}

func subToProto(s *store.Subscription) *notificationsv1.Subscription {
	return &notificationsv1.Subscription{Id: s.ID, Topic: s.Topic, CreatedAt: tz.FmtRFC3339(s.CreatedAt)}
}
