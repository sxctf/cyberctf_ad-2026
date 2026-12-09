package rest

import (
	"context"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"

	authv1 "nii-portal/gen/go/nii/auth/v1"
	notificationsv1 "nii-portal/gen/go/nii/notifications/v1"
	resultsv1 "nii-portal/gen/go/nii/results/v1"
	"nii-portal/pkg/identity"
)

type registerFn func(context.Context, *runtime.ServeMux, string, []grpc.DialOption) error

func NewHandler(ctx context.Context, grpcListenAddr, corsOrigin string) (http.Handler, error) {
	endpoint := loopback(grpcListenAddr)
	gw := runtime.NewServeMux(
		runtime.WithIncomingHeaderMatcher(func(string) (string, bool) { return "", false }),
		runtime.WithMetadata(extractClientIP),
	)
	dial := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	for _, reg := range []registerFn{
		authv1.RegisterAuthServiceHandlerFromEndpoint,
		resultsv1.RegisterLabServiceHandlerFromEndpoint,
		resultsv1.RegisterLabAdminServiceHandlerFromEndpoint,
		resultsv1.RegisterExperimentServiceHandlerFromEndpoint,
		notificationsv1.RegisterNotificationServiceHandlerFromEndpoint,
	} {
		if err := reg(ctx, gw, endpoint, dial); err != nil {
			return nil, err
		}
	}

	mux := http.NewServeMux()
	mux.Handle("/api/", gw)
	return cors(corsOrigin, mux), nil
}

func extractClientIP(_ context.Context, r *http.Request) metadata.MD {
	ip := strings.TrimSpace(r.Header.Get("X-Real-IP"))
	if ip == "" {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			ip = strings.TrimSpace(strings.Split(xff, ",")[0])
		}
	}
	if ip == "" {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err == nil {
			ip = host
		} else {
			ip = r.RemoteAddr
		}
	}
	if ip == "" {
		return nil
	}
	return metadata.Pairs(identity.MDClientIP, ip)
}

func NewServer(addr string, h http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    64 << 10,
	}
}

func cors(origin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if origin != "" && r.Header.Get("Origin") != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			if r.Method == http.MethodOptions {
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
				w.Header().Set("Access-Control-Max-Age", "600")
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func loopback(addr string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil || host == "" || host == "0.0.0.0" || host == "::" {
		return net.JoinHostPort("127.0.0.1", port)
	}
	return addr
}
