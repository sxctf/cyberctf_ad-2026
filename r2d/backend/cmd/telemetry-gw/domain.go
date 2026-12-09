package main

import (
	"time"

	"github.com/Gilfoyle3301/internal/proto"
)

type entry struct {
	wire proto.TelemetryWire
	seen time.Time
}

type DroneState struct {
	ID        int                 `json:"id"`
	Active    bool                `json:"active"`
	Telemetry proto.TelemetryWire `json:"telemetry"`
}

type Snapshot struct {
	T      int64        `json:"t"`
	Drones []DroneState `json:"drones"`
}
