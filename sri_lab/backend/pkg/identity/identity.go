package identity

import (
	"context"
	"net"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"

	authv1 "nii-portal/gen/go/nii/auth/v1"
)

const (
	MDUserID   = "x-nii-user-id"
	MDUsername = "x-nii-username"
	MDRole     = "x-nii-role"
	MDClientIP = "x-nii-client-ip"
)

type Identity struct {
	UserID   string
	Username string
	Role     authv1.Role
}

func (i Identity) IsAdmin() bool { return i.Role == authv1.Role_ROLE_ADMIN }

type ctxKey struct{}
type ipCtxKey struct{}

func NewContext(ctx context.Context, id Identity) context.Context {
	return context.WithValue(ctx, ctxKey{}, id)
}

func FromContext(ctx context.Context) (Identity, bool) {
	id, ok := ctx.Value(ctxKey{}).(Identity)
	return id, ok && id.UserID != ""
}

func WithClientIP(ctx context.Context, ip string) context.Context {
	return context.WithValue(ctx, ipCtxKey{}, ip)
}

func ClientIPFromContext(ctx context.Context) string {
	if ip, ok := ctx.Value(ipCtxKey{}).(string); ok && ip != "" {
		return ip
	}
	return ClientIPFromIncoming(ctx)
}

func OutgoingMD(id Identity, ok bool, clientIP string) metadata.MD {
	md := metadata.MD{}
	if ok && id.UserID != "" {
		md.Set(MDUserID, id.UserID)
		md.Set(MDUsername, id.Username)
		md.Set(MDRole, id.Role.String())
	}
	if clientIP != "" {
		md.Set(MDClientIP, clientIP)
	}
	return md
}

func FromIncoming(ctx context.Context) (Identity, bool) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return Identity{}, false
	}
	uid := single(md, MDUserID)
	if uid == "" {
		return Identity{}, false
	}
	role, ok := authv1.Role_value[single(md, MDRole)]
	if !ok {
		return Identity{}, false
	}
	return Identity{UserID: uid, Username: single(md, MDUsername), Role: authv1.Role(role)}, true
}

func ClientIPFromIncoming(ctx context.Context) string {
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		if ip := single(md, MDClientIP); ip != "" {
			return ip
		}
	}
	return PeerIP(ctx)
}

func PeerIP(ctx context.Context) string {
	p, ok := peer.FromContext(ctx)
	if !ok || p.Addr == nil {
		return ""
	}
	host, _, err := net.SplitHostPort(p.Addr.String())
	if err != nil {
		return p.Addr.String()
	}
	return host
}

func IsLoopbackIP(ip string) bool {
	parsed := net.ParseIP(ip)
	return parsed != nil && parsed.IsLoopback()
}

func Require(ctx context.Context) (Identity, error) {
	id, ok := FromIncoming(ctx)
	if !ok {
		return Identity{}, status.Error(codes.Unauthenticated, "authentication required")
	}
	return id, nil
}

func single(md metadata.MD, key string) string {
	v := md.Get(key)
	if len(v) != 1 {
		return ""
	}
	return v[0]
}
