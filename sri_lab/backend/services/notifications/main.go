package main

import (
	"context"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	notificationsv1 "nii-portal/gen/go/nii/notifications/v1"
	resultsv1 "nii-portal/gen/go/nii/results/v1"
	"nii-portal/pkg/env"
	"nii-portal/pkg/mongox"
	"nii-portal/pkg/server"
	"nii-portal/services/notifications/internal/payload"
	"nii-portal/services/notifications/internal/service"
	"nii-portal/services/notifications/internal/store"
)

func main() {
	log := server.Logger("notifications")
	ctx, stop := server.SignalContext()
	defer stop()

	uri, err := env.Require("MONGO_URI")
	if err != nil {
		server.Fatal(log, "config", err)
	}
	srv := server.New("notifications", log, nil, nil)

	client, db, err := mongox.Connect(ctx, log, uri)
	if err != nil {
		server.Fatal(log, "mongo", err)
	}
	defer client.Disconnect(context.Background())
	st, err := store.New(ctx, db)
	if err != nil {
		server.Fatal(log, "store", err)
	}

	resultsConn, err := grpc.NewClient(env.Get("RESULTS_ADDR", "results:50053"),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		server.Fatal(log, "dial results", err)
	}
	defer resultsConn.Close()
	labs := resultsv1.NewLabServiceClient(resultsConn)

	svc := service.New(st, payload.New(), labs, log)
	notificationsv1.RegisterNotificationServiceServer(srv.GRPC, svc)
	notificationsv1.RegisterNotificationInternalServer(srv.GRPC, svc)

	srv.SetServing(true)
	go mongox.WatchHealth(ctx, client, 10*time.Second, srv.SetServing)

	if err := srv.Serve(ctx, env.Get("LISTEN_ADDR", ":50054")); err != nil {
		server.Fatal(log, "serve", err)
	}
}
