package authz

import (
	"context"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	authv1 "nii-portal/gen/go/nii/auth/v1"
	"nii-portal/pkg/identity"
)

type RemoteAuthenticator struct {
	Client authv1.TokenServiceClient
}

func (a RemoteAuthenticator) Authenticate(ctx context.Context, token string) (identity.Identity, error) {
	if len(token) > 4096 {
		return identity.Identity{}, status.Error(codes.Unauthenticated, "invalid token")
	}
	if ip := identity.ClientIPFromContext(ctx); ip != "" {
		ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs(identity.MDClientIP, ip))
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	resp, err := a.Client.ValidateToken(ctx, &authv1.ValidateTokenRequest{AccessToken: token})
	if err != nil {
		if status.Code(err) == codes.Unauthenticated {
			return identity.Identity{}, status.Error(codes.Unauthenticated, "invalid or expired token")
		}
		return identity.Identity{}, status.Error(codes.Unavailable, "auth backend unavailable")
	}
	return identity.Identity{UserID: resp.GetUserId(), Username: resp.GetUsername(), Role: resp.GetRole()}, nil
}
