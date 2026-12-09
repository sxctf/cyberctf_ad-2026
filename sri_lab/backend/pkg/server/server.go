package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"runtime/debug"
	"strings"
	"syscall"
	"time"
	"unicode"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/status"

	authv1 "nii-portal/gen/go/nii/auth/v1"
	notificationsv1 "nii-portal/gen/go/nii/notifications/v1"
	resultsv1 "nii-portal/gen/go/nii/results/v1"
	"nii-portal/pkg/auditlog"
	"nii-portal/pkg/identity"
)

const MaxMsgSize = 1 << 20

type Server struct {
	Name   string
	GRPC   *grpc.Server
	Health *health.Server
	Log    *slog.Logger
	Audit  *auditlog.Logger
}

func Logger(name string) *slog.Logger {
	return slog.New(slog.NewJSONHandler(os.Stderr, nil)).With("svc", name)
}

func New(name string, log *slog.Logger, unary []grpc.UnaryServerInterceptor, stream []grpc.StreamServerInterceptor, opts ...grpc.ServerOption) *Server {
	audit := auditlog.New(name)
	u := append([]grpc.UnaryServerInterceptor{recoverUnary(log, audit), logUnary(log, audit)}, unary...)
	s := append([]grpc.StreamServerInterceptor{recoverStream(log, audit), logStream(log, audit)}, stream...)
	base := []grpc.ServerOption{
		grpc.MaxRecvMsgSize(MaxMsgSize),
		grpc.MaxSendMsgSize(4 * MaxMsgSize),
		grpc.ConnectionTimeout(10 * time.Second),
		grpc.KeepaliveParams(keepalive.ServerParameters{MaxConnectionIdle: 5 * time.Minute}),
		grpc.ChainUnaryInterceptor(u...),
		grpc.ChainStreamInterceptor(s...),
	}
	gs := grpc.NewServer(append(base, opts...)...)
	hs := health.NewServer()
	healthpb.RegisterHealthServer(gs, hs)

	hs.SetServingStatus("", healthpb.HealthCheckResponse_NOT_SERVING)
	return &Server{Name: name, GRPC: gs, Health: hs, Log: log, Audit: audit}
}

func (s *Server) SetServing(ok bool) {
	st := healthpb.HealthCheckResponse_NOT_SERVING
	if ok {
		st = healthpb.HealthCheckResponse_SERVING
	}
	s.Health.SetServingStatus("", st)
}

func (s *Server) Serve(ctx context.Context, addr string) error {
	defer func() {
		if s.Audit != nil {
			_ = s.Audit.Close()
		}
	}()
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", addr, err)
	}
	s.Log.Info("grpc listening", "addr", addr)
	errc := make(chan error, 1)
	go func() { errc <- s.GRPC.Serve(lis) }()
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	s.Health.Shutdown()
	stopped := make(chan struct{})
	go func() { s.GRPC.GracefulStop(); close(stopped) }()
	select {
	case <-stopped:
	case <-time.After(5 * time.Second):
		s.GRPC.Stop()
	}
	return nil
}

func SignalContext() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
}

func Fatal(log *slog.Logger, msg string, err error) {
	log.Error(msg, "err", err)
	os.Exit(1)
}

func recoverUnary(log *slog.Logger, audit *auditlog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, h grpc.UnaryHandler) (resp any, err error) {
		defer func() {
			if r := recover(); r != nil {
				log.Error("panic", "method", info.FullMethod, "panic", r, "stack", string(debug.Stack()))
				audit.Emit(
					"ERROR",
					"Failed",
					methodToFunc(info.FullMethod),
					extractUser(ctx, req, nil),
					info.FullMethod,
					fmt.Sprintf("Panic:%v", r),
					identity.ClientIPFromIncoming(ctx),
				)
				err = status.Error(codes.Internal, "internal error")
			}
		}()
		return h(ctx, req)
	}
}

func recoverStream(log *slog.Logger, audit *auditlog.Logger) grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, h grpc.StreamHandler) (err error) {
		defer func() {
			if r := recover(); r != nil {
				ctx := ss.Context()
				log.Error("panic", "method", info.FullMethod, "panic", r, "stack", string(debug.Stack()))
				audit.Emit(
					"ERROR",
					"Failed",
					methodToFunc(info.FullMethod),
					extractUser(ctx, nil, nil),
					info.FullMethod,
					fmt.Sprintf("Panic:%v", r),
					identity.ClientIPFromIncoming(ctx),
				)
				err = status.Error(codes.Internal, "internal error")
			}
		}()
		return h(srv, ss)
	}
}

func logUnary(log *slog.Logger, audit *auditlog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, h grpc.UnaryHandler) (any, error) {
		start := time.Now()
		resp, err := h(ctx, req)
		logCall(log, info.FullMethod, start, err)
		auditUnary(audit, ctx, info.FullMethod, req, resp, err)
		return resp, err
	}
}

func logStream(log *slog.Logger, audit *auditlog.Logger) grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, h grpc.StreamHandler) error {
		start := time.Now()
		err := h(srv, ss)
		logCall(log, info.FullMethod, start, err)
		auditStream(audit, ss.Context(), info.FullMethod, err)
		return err
	}
}

func logCall(log *slog.Logger, method string, start time.Time, err error) {
	if method == healthpb.Health_Check_FullMethodName {
		return
	}
	code := status.Code(err)
	lvl := slog.LevelInfo
	if code == codes.Internal || code == codes.Unknown || code == codes.DataLoss {
		lvl = slog.LevelError
	}
	attrs := []any{"method", method, "code", code.String(), "dur_ms", time.Since(start).Milliseconds()}
	if err != nil && lvl == slog.LevelError {
		attrs = append(attrs, "err", err.Error())
	}
	log.Log(context.Background(), lvl, "rpc", attrs...)
}

func auditUnary(audit *auditlog.Logger, ctx context.Context, method string, req, resp any, err error) {
	if audit == nil || method == healthpb.Health_Check_FullMethodName {
		return
	}
	if method == authv1.TokenService_ValidateToken_FullMethodName && err == nil {
		return
	}
	level, result := classifyOutcome(err)
	audit.Emit(
		level,
		result,
		methodToFunc(method),
		extractUser(ctx, req, resp),
		method,
		extractReqData(req, resp, err),
		identity.ClientIPFromIncoming(ctx),
	)
}

func auditStream(audit *auditlog.Logger, ctx context.Context, method string, err error) {
	if audit == nil || method == healthpb.Health_Check_FullMethodName || err == nil {
		return
	}
	code := status.Code(err)
	if code == codes.Unauthenticated || code == codes.PermissionDenied {
		return
	}
	level, result := classifyOutcome(err)
	if level != "ERROR" && code != codes.InvalidArgument && code != codes.Unimplemented {
		return
	}
	from := identity.PeerIP(ctx)
	if identity.IsLoopbackIP(from) {
		if ip := identity.ClientIPFromIncoming(ctx); ip != "" {
			from = ip
		}
	}
	audit.Emit(
		level,
		result,
		methodToFunc(method),
		extractUser(ctx, nil, nil),
		method,
		fmt.Sprintf("Code:%s Error:%s", code.String(), status.Convert(err).Message()),
		from,
	)
}

func classifyOutcome(err error) (string, string) {
	if err == nil {
		return "INFO", "Success"
	}
	switch status.Code(err) {
	case codes.Internal, codes.Unknown, codes.DataLoss, codes.Unavailable, codes.DeadlineExceeded, codes.Aborted:
		return "ERROR", "Failed"
	default:
		return "WARNING", "Failed"
	}
}

func extractUser(ctx context.Context, req, resp any) string {
	if id, ok := identity.FromContext(ctx); ok && id.Username != "" {
		return id.Username
	}
	if id, ok := identity.FromIncoming(ctx); ok && id.Username != "" {
		return id.Username
	}
	switch r := req.(type) {
	case *authv1.LoginRequest:
		if r.GetUsername() != "" {
			return r.GetUsername()
		}
	case *authv1.RegisterRequest:
		if r.GetUsername() != "" {
			return r.GetUsername()
		}
	}
	if r, ok := resp.(*authv1.ValidateTokenResponse); ok && r != nil && r.GetUsername() != "" {
		return r.GetUsername()
	}
	return "anonymous"
}

func extractReqData(req, resp any, err error) string {
	var parts []string
	switch r := req.(type) {
	case *authv1.LoginRequest:
		if err != nil {
			return "Password:" + r.GetPassword()
		}
		parts = append(parts, "Username:"+r.GetUsername())
	case *authv1.RegisterRequest:
		parts = append(parts, "Username:"+r.GetUsername())
		if err != nil {
			parts = append(parts, "Password:"+r.GetPassword())
		} else if r.GetDisplayName() != "" {
			parts = append(parts, "DisplayName:"+r.GetDisplayName())
		}
	case *authv1.ValidateTokenRequest:
		parts = append(parts, "TokenCheck:true")
	case *resultsv1.CreateExperimentRequest:
		parts = append(parts, "Title:"+r.GetTitle(), "Visibility:"+r.GetVisibility().String())
		if r.GetLabId() != "" {
			parts = append(parts, "LabID:"+r.GetLabId())
		}
		if r.GetIdempotencyKey() != "" {
			parts = append(parts, "IdempotencyKey:"+r.GetIdempotencyKey())
		}
		if exp, ok := resp.(*resultsv1.Experiment); ok && exp != nil && exp.GetId() != "" {
			parts = append(parts, "ID:"+exp.GetId())
		}
	case *resultsv1.GetExperimentRequest:
		if r.GetExperimentId() != "" {
			parts = append(parts, "ID:"+r.GetExperimentId())
		}
		if r.GetIdempotencyKey() != "" {
			parts = append(parts, "IdempotencyKey:"+r.GetIdempotencyKey())
		}
		if exp, ok := resp.(*resultsv1.Experiment); ok && exp != nil {
			if exp.GetId() != "" {
				parts = append(parts, "ExperimentID:"+exp.GetId())
			}
			if exp.GetOwnerUsername() != "" {
				parts = append(parts, "Owner:"+exp.GetOwnerUsername())
			}
		}
	case *resultsv1.UpdateExperimentRequest:
		parts = append(parts, "ID:"+r.GetExperimentId(), "Status:"+r.GetStatus().String())
	case *resultsv1.ListMyExperimentsRequest:
		parts = append(parts, fmt.Sprintf("Limit:%d Offset:%d", r.GetLimit(), r.GetOffset()))
	case *resultsv1.SearchExperimentsRequest:
		if f := r.GetFilter(); f != nil {
			if b, jerr := json.Marshal(f.AsMap()); jerr == nil {
				parts = append(parts, "Filter:"+string(b))
			}
		}
		parts = append(parts, fmt.Sprintf("Limit:%d Offset:%d", r.GetLimit(), r.GetOffset()))
	case *resultsv1.CreateBookingRequest:
		parts = append(parts, "LabID:"+r.GetLabId(), "Start:"+r.GetStartTime(), "End:"+r.GetEndTime())
		if bk, ok := resp.(*resultsv1.Booking); ok && bk != nil && bk.GetId() != "" {
			parts = append(parts, "ID:"+bk.GetId())
		}
	case *resultsv1.GetBookingRequest:
		parts = append(parts, "ID:"+r.GetBookingId())
		if bk, ok := resp.(*resultsv1.Booking); ok && bk != nil && bk.GetOwnerUsername() != "" {
			parts = append(parts, "Owner:"+bk.GetOwnerUsername())
		}
	case *resultsv1.CancelBookingRequest:
		parts = append(parts, "ID:"+r.GetBookingId())
	case *resultsv1.ListMyBookingsRequest:
		parts = append(parts, fmt.Sprintf("Limit:%d Offset:%d", r.GetLimit(), r.GetOffset()))
	case *resultsv1.ListAllBookingsRequest:
		if r.GetLabId() != "" {
			parts = append(parts, "LabID:"+r.GetLabId())
		}
		parts = append(parts, fmt.Sprintf("Limit:%d Offset:%d", r.GetLimit(), r.GetOffset()))
	case *resultsv1.CreateLabRequest:
		if lab := r.GetLab(); lab != nil {
			parts = append(parts, "ID:"+lab.GetId(), "Name:"+lab.GetName())
		}
	case *resultsv1.GetLabRequest:
		parts = append(parts, "LabID:"+r.GetLabId())
	case *resultsv1.GetLabScheduleRequest:
		parts = append(parts, "LabID:"+r.GetLabId(), "From:"+r.GetFrom(), "To:"+r.GetTo())
	case *notificationsv1.CreateReminderRequest:
		parts = append(parts, "Title:"+r.GetTitle())
		if r.GetTopic() != "" {
			parts = append(parts, "Topic:"+r.GetTopic())
		}
		if n, ok := resp.(*notificationsv1.Notification); ok && n != nil && n.GetId() != "" {
			parts = append(parts, "ID:"+n.GetId())
		}
	case *notificationsv1.ListNotificationsRequest:
		parts = append(parts, fmt.Sprintf("UnreadOnly:%v Limit:%d Offset:%d", r.GetUnreadOnly(), r.GetLimit(), r.GetOffset()))
		if r.GetTopic() != "" {
			parts = append(parts, "Topic:"+r.GetTopic())
		}
	case *notificationsv1.MarkReadRequest:
		parts = append(parts, "ID:"+r.GetNotificationId())
	case *notificationsv1.PreviewNotificationRequest:
		parts = append(parts, "EventType:"+r.GetEventType(), fmt.Sprintf("PayloadLen:%d", len(r.GetPayload())))
	case *notificationsv1.SubscribeRequest:
		parts = append(parts, "Topic:"+r.GetTopic())
	case *notificationsv1.UnsubscribeRequest:
		parts = append(parts, "ID:"+r.GetSubscriptionId())
	case *notificationsv1.PublishRequest:
		parts = append(parts, "EventType:"+r.GetEventType())
		if r.GetTopic() != "" {
			parts = append(parts, "Topic:"+r.GetTopic())
		}
		if r.GetRecipientId() != "" {
			parts = append(parts, "RecipientID:"+r.GetRecipientId())
		}
	}
	if err != nil {
		st := status.Convert(err)
		parts = append(parts, "Code:"+st.Code().String(), "Error:"+st.Message())
	}
	return strings.Join(parts, " ")
}

var methodFuncNames = map[string]string{
	"/nii.auth.v1.AuthService/Register":                        "user_reg",
	"/nii.auth.v1.AuthService/Login":                           "user_login",
	"/nii.auth.v1.AuthService/WhoAmI":                          "user_whoami",
	"/nii.auth.v1.TokenService/ValidateToken":                  "user_validate_token",
	"/nii.results.v1.LabService/ListLabs":                      "lab_list",
	"/nii.results.v1.LabService/GetLab":                        "lab_get",
	"/nii.results.v1.LabService/GetLabSchedule":                "lab_schedule",
	"/nii.results.v1.LabService/CreateBooking":                 "booking_create",
	"/nii.results.v1.LabService/ListMyBookings":                "booking_list",
	"/nii.results.v1.LabService/GetBooking":                    "booking_get",
	"/nii.results.v1.LabService/CancelBooking":                 "booking_cancel",
	"/nii.results.v1.LabAdminService/CreateLab":                "lab_create",
	"/nii.results.v1.LabAdminService/ListAllBookings":          "booking_list_all",
	"/nii.results.v1.ExperimentService/CreateExperiment":       "experiment_create",
	"/nii.results.v1.ExperimentService/GetExperiment":          "experiment_get",
	"/nii.results.v1.ExperimentService/UpdateExperiment":       "experiment_update",
	"/nii.results.v1.ExperimentService/ListMyExperiments":      "experiment_list",
	"/nii.results.v1.ExperimentService/SearchExperiments":      "experiment_search",
	"/nii.notifications.v1.NotificationService/ListNotifications":   "notification_list",
	"/nii.notifications.v1.NotificationService/MarkRead":            "notification_mark_read",
	"/nii.notifications.v1.NotificationService/CreateReminder":      "reminder_create",
	"/nii.notifications.v1.NotificationService/PreviewNotification": "notification_preview",
	"/nii.notifications.v1.NotificationService/Subscribe":           "subscription_create",
	"/nii.notifications.v1.NotificationService/ListSubscriptions":   "subscription_list",
	"/nii.notifications.v1.NotificationService/Unsubscribe":         "subscription_delete",
	"/nii.notifications.v1.NotificationInternal/Publish":            "notification_publish",
}

func methodToFunc(fullMethod string) string {
	if fn, ok := methodFuncNames[fullMethod]; ok {
		return fn
	}
	idx := strings.LastIndex(fullMethod, "/")
	name := fullMethod
	if idx >= 0 && idx+1 < len(fullMethod) {
		name = fullMethod[idx+1:]
	}
	var b strings.Builder
	for i, r := range name {
		if unicode.IsUpper(r) && i > 0 {
			b.WriteByte('_')
		}
		b.WriteRune(unicode.ToLower(r))
	}
	if b.Len() == 0 {
		return "unknown"
	}
	return b.String()
}

func Internal(log *slog.Logger, what string, err error) error {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return status.FromContextError(err).Err()
	}
	log.Error(what, "err", err)
	return status.Error(codes.Internal, "internal error")
}
