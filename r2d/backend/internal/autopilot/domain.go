package autopilot

import (
	"math"

	"github.com/bluenviron/gomavlib/v3/pkg/dialects/ardupilotmega"
	"github.com/bluenviron/gomavlib/v3/pkg/dialects/common"
)

const MetersPerHex float32 = 10.0

func hexToMeters(q, r int) (x, y float32) {
	return float32(q) * MetersPerHex, float32(r) * MetersPerHex
}

func metersToHex(x, y float32) (q, r int) {
	return int(math.Round(float64(x / MetersPerHex))),
		int(math.Round(float64(y / MetersPerHex)))
}

type Autopilot interface {
	Takeoff(alt float32) error
	GoTo(q, r int) error
	Loiter() error
	ReturnToLaunch() error
	Telemetry() Telemetry
	Arm() error
	SetMode(mode ardupilotmega.COPTER_MODE) error
}

type Telemetry struct {
	Q, R                        int
	X, Y                        float32
	Alt                         float32
	Yaw                         float32
	Vx, Vy                      float32
	Mode                        string
	Armed                       bool
	Reached                     bool
	PrearmOK                    bool
	GPSFix                      int
	HomeSet                     bool
	LastStatusText              string
	EKFHealthy                  bool
	ModeAck, ArmAck, TakeoffAck common.MAV_RESULT
}

func NewTelemetry() *Telemetry {
	return &Telemetry{
		ModeAck:    255,
		ArmAck:     255,
		TakeoffAck: 255,
	}
}
