package main

import (
	"context"
	"errors"
	"net/http"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	authv1 "nii-portal/gen/go/nii/auth/v1"
	notificationsv1 "nii-portal/gen/go/nii/notifications/v1"
	resultsv1 "nii-portal/gen/go/nii/results/v1"
	"nii-portal/pkg/env"
	"nii-portal/pkg/server"
	"nii-portal/services/gateway/internal/authz"
	"nii-portal/services/gateway/internal/proxy"
	"nii-portal/services/gateway/internal/rest"
)

func main() {
	log := server.Logger("gateway")
	ctx, stop := server.SignalContext()
	defer stop()

	listen := env.Get("LISTEN_ADDR", ":50051")
	dial := func(key, def string) *grpc.ClientConn {
		addr := env.Get(key, def)
		conn, err := grpc.NewClient(addr,
			grpc.WithTransportCredentials(insecure.NewCredentials()),
			grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(4*server.MaxMsgSize)),
		)
		if err != nil {
			server.Fatal(log, "dial "+key, err)
		}
		return conn
	}
	authConn := dial("AUTH_ADDR", "auth:50052")
	resultsConn := dial("RESULTS_ADDR", "results:50053")
	notifConn := dial("NOTIFICATIONS_ADDR", "notifications:50054")
	defer authConn.Close()
	defer resultsConn.Close()
	defer notifConn.Close()

	router := proxy.NewRouter()
	router.Route(authv1.AuthService_ServiceDesc.ServiceName, authConn)
	router.Route(resultsv1.LabService_ServiceDesc.ServiceName, resultsConn)
	router.Route(resultsv1.LabAdminService_ServiceDesc.ServiceName, resultsConn)
	router.Route(resultsv1.ExperimentService_ServiceDesc.ServiceName, resultsConn)
	router.Route(notificationsv1.NotificationService_ServiceDesc.ServiceName, notifConn)

	az := authz.NewInterceptor(
		authz.DefaultPolicy(),
		authz.RemoteAuthenticator{Client: authv1.NewTokenServiceClient(authConn)},
		log,
	)
	srv := server.New("gateway", log,
		[]grpc.UnaryServerInterceptor{az.Unary()},
		[]grpc.StreamServerInterceptor{az.Stream()},
		grpc.ForceServerCodec(proxy.Codec()),
		grpc.UnknownServiceHandler(router.Handle),
	)
	az.SetAudit(srv.Audit)

	go serveHTTP(ctx, srv, listen)

	srv.SetServing(true)
	if err := srv.Serve(ctx, listen); err != nil {
		server.Fatal(log, "serve", err)
	}
}

func serveHTTP(ctx context.Context, srv *server.Server, grpcListen string) {
	h, err := rest.NewHandler(ctx, grpcListen, env.Get("CORS_ORIGIN", ""))
	if err != nil {
		server.Fatal(srv.Log, "rest", err)
	}
	hs := rest.NewServer(env.Get("HTTP_ADDR", ":8080"), h)
	go func() {
		<-ctx.Done()
		_ = hs.Shutdown(context.Background())
	}()
	srv.Log.Info("HTTP REST", "addr", hs.Addr)
	if err := hs.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		server.Fatal(srv.Log, "http", err)
	}
}
