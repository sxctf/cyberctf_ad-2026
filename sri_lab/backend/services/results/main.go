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
	"nii-portal/services/results/internal/filter"
	"nii-portal/services/results/internal/idem"
	"nii-portal/services/results/internal/notify"
	"nii-portal/services/results/internal/service"
	"nii-portal/services/results/internal/store"
)

func main() {
	log := server.Logger("results")
	ctx, stop := server.SignalContext()
	defer stop()

	uri, err := env.Require("MONGO_URI")
	if err != nil {
		server.Fatal(log, "config", err)
	}
	srv := server.New("results", log, nil, nil)

	client, db, err := mongox.Connect(ctx, log, uri)
	if err != nil {
		server.Fatal(log, "mongo", err)
	}
	defer client.Disconnect(context.Background())
	st, err := store.New(ctx, db)
	if err != nil {
		server.Fatal(log, "store", err)
	}
	if err := st.SeedLabs(ctx, service.DefaultLabs); err != nil {
		server.Fatal(log, "seed", err)
	}

	var pub notify.Publisher = notify.Noop{}
	if addr := env.Get("NOTIFICATIONS_ADDR", ""); addr != "" {
		conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			server.Fatal(log, "dial notifications", err)
		}
		defer conn.Close()
		pub = notify.GRPC{Client: notificationsv1.NewNotificationInternalClient(conn), Log: log}
	} else {
		log.Warn("NOTIFICATIONS_ADDR not set — domain events are not published")
	}

	svc := service.New(st, filter.New(), idem.New(), pub, log)
	resultsv1.RegisterLabServiceServer(srv.GRPC, svc)
	resultsv1.RegisterLabAdminServiceServer(srv.GRPC, svc)
	resultsv1.RegisterExperimentServiceServer(srv.GRPC, svc)

	srv.SetServing(true)
	go mongox.WatchHealth(ctx, client, 10*time.Second, srv.SetServing)

	if err := srv.Serve(ctx, env.Get("LISTEN_ADDR", ":50053")); err != nil {
		server.Fatal(log, "serve", err)
	}
}
