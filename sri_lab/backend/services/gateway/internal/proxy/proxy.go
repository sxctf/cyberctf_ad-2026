package proxy

import (
	"context"
	"errors"
	"io"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"nii-portal/pkg/identity"
	"nii-portal/services/gateway/internal/authz"
)

const DefaultTimeout = 10 * time.Second

type Router struct {
	routes map[string]*grpc.ClientConn
}

func NewRouter() *Router { return &Router{routes: map[string]*grpc.ClientConn{}} }

func (r *Router) Route(service string, conn *grpc.ClientConn) { r.routes[service] = conn }

func (r *Router) Handle(_ any, ss grpc.ServerStream) error {
	ctx := ss.Context()
	method, ok := authz.MethodFromContext(ctx)
	if !ok {
		return status.Error(codes.PermissionDenied, "access denied")
	}
	conn, ok := r.routes[authz.ServiceOf(method)]
	if !ok {
		return status.Error(codes.Unimplemented, "unknown method")
	}

	var in Frame
	if err := ss.RecvMsg(&in); err != nil {
		if errors.Is(err, io.EOF) {
			return status.Error(codes.InvalidArgument, "missing request message")
		}
		return err
	}
	var extra Frame
	if err := ss.RecvMsg(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return status.Error(codes.InvalidArgument, "only unary calls are supported")
		}
		return err
	}

	id, authed := identity.FromContext(ctx)
	clientIP := identity.ClientIPFromContext(ctx)
	out := metadata.NewOutgoingContext(ctx, identity.OutgoingMD(id, authed, clientIP))
	if _, has := out.Deadline(); !has {
		var cancel context.CancelFunc
		out, cancel = context.WithTimeout(out, DefaultTimeout)
		defer cancel()
	}

	var resp Frame
	if err := conn.Invoke(out, method, &in, &resp, grpc.ForceCodec(Codec())); err != nil {
		return status.Convert(err).Err()
	}
	return ss.SendMsg(&resp)
}
