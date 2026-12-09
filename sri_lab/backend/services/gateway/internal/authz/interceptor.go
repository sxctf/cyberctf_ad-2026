package authz

import (
	"context"
	"log/slog"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"nii-portal/pkg/auditlog"
	"nii-portal/pkg/identity"
)

type Authenticator interface {
	Authenticate(ctx context.Context, token string) (identity.Identity, error)
}

type Interceptor struct {
	policy Policy
	authn  Authenticator
	log    *slog.Logger
	audit  *auditlog.Logger
}

func NewInterceptor(p Policy, a Authenticator, log *slog.Logger) *Interceptor {
	return &Interceptor{policy: p, authn: a, log: log}
}

func (i *Interceptor) SetAudit(a *auditlog.Logger) {
	i.audit = a
}

type methodKey struct{}

func MethodFromContext(ctx context.Context) (string, bool) {
	m, ok := ctx.Value(methodKey{}).(string)
	return m, ok
}

var errDenied = status.Error(codes.PermissionDenied, "access denied")

func resolveClientIP(ctx context.Context) string {
	peerIP := identity.PeerIP(ctx)
	if identity.IsLoopbackIP(peerIP) {
		if ip := identity.ClientIPFromIncoming(ctx); ip != "" {
			return ip
		}
	}
	return peerIP
}

func (i *Interceptor) emitAuthz(level, result, user, req, reqdata, fromhost string) {
	if i.audit == nil {
		return
	}
	i.audit.Emit(level, result, "user_authz", user, req, reqdata, fromhost)
}

func (i *Interceptor) authorize(ctx context.Context, fullMethod string) (context.Context, error) {
	clientIP := resolveClientIP(ctx)
	ctx = identity.WithClientIP(ctx, clientIP)

	res := resolveMethod(fullMethod)
	if !res.OK {
		i.log.Warn("authz: unresolved method", "method", fullMethod)
		i.emitAuthz("WARNING", "Failed", "anonymous", fullMethod, "Reason:unresolved_method", clientIP)
		return nil, errDenied
	}
	access := res.Fallback
	if rule, found := i.policy.Lookup(res.AuthzMethod); found {
		access = rule.Access
	}
	if access == Deny {
		i.emitAuthz("WARNING", "Failed", "anonymous", fullMethod, "Reason:policy_deny", clientIP)
		return nil, errDenied
	}
	ctx = context.WithValue(ctx, methodKey{}, res.RouteMethod)
	if access == Public {
		if token := bearerToken(ctx); token != "" {
			if id, err := i.authn.Authenticate(ctx, token); err == nil {
				ctx = identity.NewContext(ctx, id)
			}
		}
		return ctx, nil
	}
	token := bearerToken(ctx)
	if token == "" {
		i.emitAuthz("WARNING", "Failed", "anonymous", fullMethod, "Reason:missing_bearer_token", clientIP)
		return nil, status.Error(codes.Unauthenticated, "missing bearer token")
	}
	id, err := i.authn.Authenticate(ctx, token)
	if err != nil {
		lvl := "WARNING"
		if status.Code(err) == codes.Unavailable {
			lvl = "ERROR"
		}
		i.emitAuthz(lvl, "Failed", "anonymous", fullMethod, "Reason:"+status.Convert(err).Message(), clientIP)
		return nil, err
	}
	if access == AdminOnly && !id.IsAdmin() {
		i.emitAuthz("WARNING", "Failed", id.Username, res.RouteMethod, "Reason:admin_required Role:"+id.Role.String(), clientIP)
		return nil, errDenied
	}
	i.emitAuthz("INFO", "Success", id.Username, res.RouteMethod, "Role:"+id.Role.String(), clientIP)
	return identity.NewContext(ctx, id), nil
}

func (i *Interceptor) Unary() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, h grpc.UnaryHandler) (any, error) {
		ctx, err := i.authorize(ctx, info.FullMethod)
		if err != nil {
			return nil, err
		}
		return h(ctx, req)
	}
}

func (i *Interceptor) Stream() grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, h grpc.StreamHandler) error {
		ctx, err := i.authorize(ss.Context(), info.FullMethod)
		if err != nil {
			return err
		}
		return h(srv, &ctxStream{ServerStream: ss, ctx: ctx})
	}
}

type ctxStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (s *ctxStream) Context() context.Context { return s.ctx }

func bearerToken(ctx context.Context) string {
	md, _ := metadata.FromIncomingContext(ctx)
	v := md.Get("authorization")
	if len(v) != 1 {
		return ""
	}
	scheme, tok, ok := strings.Cut(v[0], " ")
	if !ok || !strings.EqualFold(scheme, "bearer") {
		return ""
	}
	return strings.TrimSpace(tok)
}
