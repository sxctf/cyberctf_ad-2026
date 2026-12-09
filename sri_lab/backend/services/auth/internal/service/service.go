package service

import (
	"context"
	"errors"
	"log/slog"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	authv1 "nii-portal/gen/go/nii/auth/v1"
	"nii-portal/pkg/identity"
	"nii-portal/pkg/ids"
	"nii-portal/pkg/server"
	"nii-portal/pkg/tz"
	"nii-portal/services/auth/internal/store"
	"nii-portal/services/auth/internal/tokens"
)

const (
	minPassword    = 8
	maxPassword    = 72
	maxDisplayName = 64
	bcryptCost     = 10
)

var usernameRe = regexp.MustCompile(`^[A-Za-z0-9_.-]{3,32}$`)

var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("nii-dummy-password"), bcryptCost)

type Service struct {
	authv1.UnimplementedAuthServiceServer
	authv1.UnimplementedTokenServiceServer

	store  store.Store
	tokens *tokens.Issuer
	log    *slog.Logger
}

func New(st store.Store, ti *tokens.Issuer, log *slog.Logger) *Service {
	return &Service{store: st, tokens: ti, log: log}
}

func (s *Service) BootstrapAdmin(ctx context.Context, password string) error {
	if err := validatePassword(password); err != nil {
		return err
	}
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return err
	}
	return s.store.Upsert(ctx, &store.User{
		ID: ids.New(), Username: "admin", DisplayName: "Labs Administrator",
		PasswordHash: string(h), Role: int32(authv1.Role_ROLE_ADMIN), CreatedAt: time.Now().UTC(),
	})
}

func (s *Service) Register(ctx context.Context, req *authv1.RegisterRequest) (*authv1.RegisterResponse, error) {
	if !usernameRe.MatchString(req.GetUsername()) {
		return nil, status.Error(codes.InvalidArgument, "username must match ^[A-Za-z0-9_.-]{3,32}$")
	}
	if err := validatePassword(req.GetPassword()); err != nil {
		return nil, err
	}
	display := strings.TrimSpace(req.GetDisplayName())
	if display == "" {
		display = req.GetUsername()
	}
	if !utf8.ValidString(display) || utf8.RuneCountInString(display) > maxDisplayName {
		return nil, status.Errorf(codes.InvalidArgument, "display_name: up to %d characters", maxDisplayName)
	}
	h, err := bcrypt.GenerateFromPassword([]byte(req.GetPassword()), bcryptCost)
	if err != nil {
		return nil, server.Internal(s.log, "bcrypt", err)
	}
	u := &store.User{
		ID:           ids.New(),
		Username:     req.GetUsername(),
		DisplayName:  display,
		PasswordHash: string(h),
		Role:         int32(authv1.Role_ROLE_RESEARCHER),
		CreatedAt:    time.Now().UTC().Truncate(time.Millisecond),
	}
	if err := s.store.Create(ctx, u); err != nil {
		if errors.Is(err, store.ErrExists) {
			return nil, status.Error(codes.AlreadyExists, "username already taken")
		}
		return nil, server.Internal(s.log, "create user", err)
	}
	return &authv1.RegisterResponse{User: toProto(u)}, nil
}

func (s *Service) Login(ctx context.Context, req *authv1.LoginRequest) (*authv1.LoginResponse, error) {
	badCreds := status.Error(codes.Unauthenticated, "invalid username or password")
	if len(req.GetPassword()) > maxPassword || len(req.GetUsername()) > 64 {
		return nil, badCreds
	}
	u, err := s.store.ByUsername(ctx, req.GetUsername())
	if err != nil {
		if !errors.Is(err, store.ErrNotFound) {
			return nil, server.Internal(s.log, "lookup user", err)
		}
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(req.GetPassword()))
		return nil, badCreds
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.GetPassword())) != nil {
		return nil, badCreds
	}
	tok, exp, err := s.tokens.Issue(u.ID, u.Username, u.Role)
	if err != nil {
		return nil, server.Internal(s.log, "issue token", err)
	}
	return &authv1.LoginResponse{AccessToken: tok, ExpiresAt: tz.FmtRFC3339(exp), User: toProto(u)}, nil
}

func (s *Service) WhoAmI(ctx context.Context, _ *authv1.WhoAmIRequest) (*authv1.User, error) {
	id, err := identity.Require(ctx)
	if err != nil {
		return nil, err
	}
	u, err := s.store.ByID(ctx, id.UserID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "user not found")
		}
		return nil, server.Internal(s.log, "lookup user", err)
	}
	return toProto(u), nil
}

func (s *Service) ValidateToken(ctx context.Context, req *authv1.ValidateTokenRequest) (*authv1.ValidateTokenResponse, error) {
	c, err := s.tokens.Parse(req.GetAccessToken())
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid or expired token")
	}
	u, err := s.store.ByID(ctx, c.Subject)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, status.Error(codes.Unauthenticated, "invalid or expired token")
		}
		return nil, server.Internal(s.log, "lookup user", err)
	}
	return &authv1.ValidateTokenResponse{
		UserId:    u.ID,
		Username:  u.Username,
		Role:      authv1.Role(u.Role),
		ExpiresAt: timestamppb.New(c.ExpiresAt.Time),
	}, nil
}

func validatePassword(p string) error {
	if len(p) < minPassword || len(p) > maxPassword {
		return status.Errorf(codes.InvalidArgument, "password: %d..%d bytes", minPassword, maxPassword)
	}
	return nil
}

func toProto(u *store.User) *authv1.User {
	return &authv1.User{
		Id:          u.ID,
		Username:    u.Username,
		DisplayName: u.DisplayName,
		Role:        authv1.Role(u.Role),
		CreatedAt:   tz.FmtRFC3339(u.CreatedAt),
	}
}
