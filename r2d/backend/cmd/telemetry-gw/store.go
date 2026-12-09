package main

import (
	"sync"
	"time"

	"github.com/Gilfoyle3301/internal/proto"
)

type store struct {
	mu     sync.Mutex
	drones map[int]entry
}

func newStore() *store {
	return &store{
		mu:     sync.Mutex{},
		drones: make(map[int]entry),
	}
}

func (s *store) put(id int, w proto.TelemetryWire) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.drones[id] = entry{seen: time.Now(), wire: w}
}

func (s *store) snapshot() []DroneState {
	s.mu.Lock()
	drones := make([]DroneState, 0, len(s.drones))
	for id, d := range s.drones {
		active := time.Since(d.seen) < 5*time.Second
		drones = append(drones, DroneState{ID: id, Active: active, Telemetry: d.wire})
	}
	s.mu.Unlock()
	return drones
}
