package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/coder/websocket"
)

type Server struct {
	subscriberMessageBuffer int
	serveMux                http.ServeMux
	store                   *store
	hub                     *Hub
}

func NewServer() *Server {
	s := &Server{
		subscriberMessageBuffer: 16,
		hub:                     newHub(),
		store:                   newStore(),
	}

	s.serveMux.HandleFunc("/subscribe", s.subscribeHandler)
	s.serveMux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	})
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.serveMux.ServeHTTP(w, r)
}

func (s *Server) subscribeHandler(w http.ResponseWriter, r *http.Request) {
	err := s.subscribe(w, r)
	if errors.Is(err, context.Canceled) {
		return
	}
	if websocket.CloseStatus(err) == websocket.StatusNormalClosure ||
		websocket.CloseStatus(err) == websocket.StatusGoingAway {
		return
	}
	if err != nil {
		slog.Error("subscribe failed", "error", err)
		return
	}
}

func (s *Server) subscribe(w http.ResponseWriter, r *http.Request) error {
	sub := &subscriber{
		send: make(chan []byte, s.subscriberMessageBuffer),
	}
	s.hub.add(sub)
	defer s.hub.remove(sub)

	c, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: []string{"*"}})
	if err != nil {
		return err
	}
	defer c.CloseNow()

	ctx := c.CloseRead(context.Background())

	for {
		select {
		case msg := <-sub.send:
			err := writeTimeout(ctx, time.Second*5, c, msg)
			if err != nil {
				return err
			}
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func writeTimeout(ctx context.Context, timeout time.Duration, c *websocket.Conn, msg []byte) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	return c.Write(ctx, websocket.MessageText, msg)
}
