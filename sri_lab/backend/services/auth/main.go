package main

import (
	"context"
	"time"

	authv1 "nii-portal/gen/go/nii/auth/v1"
	"nii-portal/pkg/env"
	"nii-portal/pkg/mongox"
	"nii-portal/pkg/server"
	"nii-portal/services/auth/internal/service"
	"nii-portal/services/auth/internal/store"
	"nii-portal/services/auth/internal/tokens"
)

func main() {
	log := server.Logger("auth")
	ctx, stop := server.SignalContext()
	defer stop()

	secret, err := env.Require("JWT_SECRET")
	if err != nil {
		server.Fatal(log, "config", err)
	}
	if secret == "change-me" || len(secret) < 16 {
		log.Warn("JWT_SECRET is weak — set a strong value in .env")
	}
	ttl, err := time.ParseDuration(env.Get("TOKEN_TTL", "12h"))
	if err != nil || ttl <= 0 {
		server.Fatal(log, "config", err)
	}
	issuer, err := tokens.NewIssuer(secret, ttl)
	if err != nil {
		server.Fatal(log, "config", err)
	}

	srv := server.New("auth", log, nil, nil)

	var st store.Store
	if uri := env.Get("MONGO_URI", ""); uri != "" {
		client, db, err := mongox.Connect(ctx, log, uri)
		if err != nil {
			server.Fatal(log, "mongo", err)
		}
		defer client.Disconnect(context.Background())
		if st, err = store.NewMongo(ctx, db); err != nil {
			server.Fatal(log, "mongo", err)
		}
		go mongox.WatchHealth(ctx, client, 10*time.Second, srv.SetServing)
	} else {
		log.Warn("MONGO_URI not set — using in-memory user store (lost on restart)")
		st = store.NewMemory()
	}

	svc := service.New(st, issuer, log)
	if pw := env.Get("ADMIN_BOOTSTRAP_PASSWORD", ""); pw != "" {
		if err := svc.BootstrapAdmin(ctx, pw); err != nil {
			server.Fatal(log, "admin bootstrap", err)
		}
		log.Info("admin account bootstrapped")
	}

	authv1.RegisterAuthServiceServer(srv.GRPC, svc)
	authv1.RegisterTokenServiceServer(srv.GRPC, svc)
	srv.SetServing(true)

	if err := srv.Serve(ctx, env.Get("LISTEN_ADDR", ":50052")); err != nil {
		server.Fatal(log, "serve", err)
	}
}
