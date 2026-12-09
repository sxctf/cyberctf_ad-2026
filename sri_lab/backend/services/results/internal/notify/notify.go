package notify

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	notificationsv1 "nii-portal/gen/go/nii/notifications/v1"
)

type Publisher interface {
	Publish(eventType, topic, recipientID string, payload any)
}

type Noop struct{}

func (Noop) Publish(string, string, string, any) {}

type GRPC struct {
	Client notificationsv1.NotificationInternalClient
	Log    *slog.Logger
}

func (g GRPC) Publish(eventType, topic, recipientID string, payload any) {
	raw, err := json.Marshal(payload)
	if err != nil {
		g.Log.Error("notify: marshal payload", "event", eventType, "err", err)
		return
	}
	req := &notificationsv1.PublishRequest{EventType: eventType, Topic: topic, RecipientId: recipientID, Payload: raw}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := g.Client.Publish(ctx, req); err != nil {
			g.Log.Warn("notify: publish failed", "event", eventType, "err", err)
		}
	}()
}
