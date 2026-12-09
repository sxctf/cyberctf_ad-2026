package autopilot

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/bluenviron/gomavlib/v3"
	"github.com/bluenviron/gomavlib/v3/pkg/dialects/ardupilotmega"
	"github.com/bluenviron/gomavlib/v3/pkg/dialects/common"
)

var ErrNotImplemented = errors.New("mavlink autopilot: not implemented yet (see gomavlib-primer.md)")

type MAVLinkAutopilot struct {
	Endpoint     string
	TargetSystem byte
	node         *gomavlib.Node
	mu           sync.Mutex
	state        Telemetry
	initializing bool
}

func NewMAVLink(endpoint string, sysid byte) *MAVLinkAutopilot {
	return &MAVLinkAutopilot{
		Endpoint:     endpoint,
		TargetSystem: sysid,
		state:        Telemetry{Mode: "offline"},
	}
}

func (a *MAVLinkAutopilot) Connect() error {

	node := gomavlib.Node{
		Dialect:     ardupilotmega.Dialect,
		OutVersion:  gomavlib.V2,
		OutSystemID: 254,
		Endpoints:   []gomavlib.EndpointConf{gomavlib.EndpointUDPServer{Address: a.Endpoint}},
	}
	if err := node.Initialize(); err != nil {
		slog.Error("mavlink: node initialize failed", "endpoint", a.Endpoint, "error", err)
		return err
	}

	a.node = &node
	go a.readLoop(&node)

	return nil
}

func (a *MAVLinkAutopilot) readLoop(node *gomavlib.Node) {

	telemetry := NewTelemetry()

	for evt := range node.Events() {
		switch e := evt.(type) {
		case *gomavlib.EventChannelOpen:
			if err := node.WriteMessageAll(&ardupilotmega.MessageCommandLong{
				TargetSystem:    a.TargetSystem,
				TargetComponent: 0,
				Command:         common.MAV_CMD(ardupilotmega.MAV_CMD_SET_MESSAGE_INTERVAL),
				Param1:          32,
				Param2:          100000,
			}); err != nil {
				slog.Error("mavlink: request position stream failed", "sysid", a.TargetSystem, "error", err)
			}
			a.mu.Lock()
			if a.initializing {
				a.mu.Unlock()
				continue
			}
			a.initializing = true
			a.mu.Unlock()
			go func() {
				defer func() {
					a.mu.Lock()
					a.initializing = false
					a.mu.Unlock()
				}()
				a.initialize()
			}()

		case *gomavlib.EventFrame:
			switch msg := e.Message().(type) {
			case *ardupilotmega.MessageLocalPositionNed:
				telemetry.Vx = msg.Vx
				telemetry.Vy = msg.Vy
				telemetry.X = msg.X
				telemetry.Y = msg.Y
				telemetry.Alt = -msg.Z
				telemetry.Q, telemetry.R = metersToHex(msg.X, msg.Y)
				a.setState(*telemetry)
			case *ardupilotmega.MessageAttitude:
				telemetry.Yaw = msg.Yaw
				a.setState(*telemetry)
			case *ardupilotmega.MessageSysStatus:
				telemetry.PrearmOK = msg.OnboardControlSensorsHealth&common.MAV_SYS_STATUS_PREARM_CHECK != 0
				a.setState(*telemetry)
			case *ardupilotmega.MessageGpsRawInt:
				telemetry.GPSFix = int(msg.FixType)
				a.setState(*telemetry)
			case *ardupilotmega.MessageEkfStatusReport:
				f := msg.Flags
				telemetry.EKFHealthy = f&ardupilotmega.EKF_ATTITUDE != 0 &&
					f&ardupilotmega.EKF_VELOCITY_HORIZ != 0 &&
					f&ardupilotmega.EKF_POS_HORIZ_ABS != 0
				a.setState(*telemetry)
			case *ardupilotmega.MessageStatustext:
				telemetry.LastStatusText = msg.Text
				slog.Info("AP", "text", msg.Text)
				a.setState(*telemetry)
			case *ardupilotmega.MessageCommandAck:
				switch msg.Command {
				case common.MAV_CMD(ardupilotmega.MAV_CMD_NAV_TAKEOFF):
					telemetry.TakeoffAck = msg.Result
					a.setState(*telemetry)
				case common.MAV_CMD(ardupilotmega.MAV_CMD_COMPONENT_ARM_DISARM):
					telemetry.ArmAck = msg.Result
					a.setState(*telemetry)
				case common.MAV_CMD(ardupilotmega.MAV_CMD_DO_SET_MODE):
					telemetry.ModeAck = msg.Result
					a.setState(*telemetry)
				}
			case *ardupilotmega.MessageHeartbeat:
				armed := msg.BaseMode&ardupilotmega.MAV_MODE_FLAG_SAFETY_ARMED != 0
				telemetry.Armed = armed
				telemetry.Mode = ardupilotmega.COPTER_MODE(msg.CustomMode).String()
				a.setState(*telemetry)
			}
		}
	}
}

func (a *MAVLinkAutopilot) initialize() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	if err := waitForCondition(ctx, 2*time.Minute, func() bool {
		t := a.Telemetry()
		return t.PrearmOK && t.GPSFix >= 3 && t.EKFHealthy
	}); err != nil {
		slog.Error("mavlink: prearm wait failed", "error", err)
		return
	}
	for ctx.Err() == nil {
		if err := a.SetMode(ardupilotmega.COPTER_MODE_GUIDED); err != nil {
			slog.Warn("mavlink: set guided failed", "error", err)
			time.Sleep(2 * time.Second)
			continue
		}
		if err := waitForCondition(ctx, 15*time.Second, func() bool {
			return a.Telemetry().Mode == "COPTER_MODE_GUIDED"
		}); err != nil {
			slog.Warn("mavlink: guided wait failed", "error", err)
			continue
		}
		if err := a.Arm(); err != nil {
			slog.Warn("mavlink: arm failed", "error", err)
			time.Sleep(2 * time.Second)
			continue
		}
		if err := waitForCondition(ctx, 15*time.Second, func() bool {
			return a.Telemetry().Armed
		}); err != nil {
			slog.Warn("mavlink: arm wait failed", "error", err)
			continue
		}
		if a.Telemetry().Alt >= 9.5 {
			slog.Info("mavlink: drone ready")
			return
		}
		if err := a.Takeoff(10); err != nil {
			slog.Warn("mavlink: takeoff failed", "error", err)
			time.Sleep(2 * time.Second)
			continue
		}
		if err := waitForCondition(ctx, 15*time.Second, func() bool {
			return a.Telemetry().TakeoffAck == 0
		}); err != nil {
			slog.Warn("mavlink: takeoff ack wait failed", "error", err)
			continue
		}
		if err := waitForCondition(ctx, 45*time.Second, func() bool {
			return a.Telemetry().Alt >= 9.5
		}); err != nil {
			slog.Warn("mavlink: altitude wait failed", "error", err)
			continue
		}
		slog.Info("mavlink: drone ready")
		return
	}
	slog.Error("mavlink: initialization deadline exceeded", "error", ctx.Err())
}

func waitForCondition(ctx context.Context, timeout time.Duration, check func() bool) error {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	t := time.After(timeout)
	for {
		select {
		case <-ticker.C:
			if check() {
				return nil
			}
		case <-ctx.Done():
			return fmt.Errorf("operation canceled: %w", ctx.Err())
		case <-t:
			return fmt.Errorf("timeout waiting for condition")
		}
	}
}

func (a *MAVLinkAutopilot) setState(t Telemetry) {
	a.mu.Lock()
	a.state = t
	a.mu.Unlock()
}

func (a *MAVLinkAutopilot) Telemetry() Telemetry {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.state
}

func (a *MAVLinkAutopilot) Takeoff(alt float32) error {
	return a.node.WriteMessageAll(&ardupilotmega.MessageCommandLong{
		TargetSystem:    a.TargetSystem,
		TargetComponent: 1,
		Command:         common.MAV_CMD(ardupilotmega.MAV_CMD_NAV_TAKEOFF),
		Param7:          alt,
	})

}

func (a *MAVLinkAutopilot) Arm() error {
	return a.node.WriteMessageAll(&ardupilotmega.MessageCommandLong{
		TargetSystem:    a.TargetSystem,
		TargetComponent: 1,
		Command:         common.MAV_CMD(ardupilotmega.MAV_CMD_COMPONENT_ARM_DISARM),
		Param1:          1,
	})

}

func (a *MAVLinkAutopilot) GoTo(q, r int) error {
	x, y := hexToMeters(q, r)
	alt := a.Telemetry().Alt
	return a.node.WriteMessageAll(&ardupilotmega.MessageSetPositionTargetLocalNed{
		TargetSystem:    a.TargetSystem,
		TargetComponent: 1,
		CoordinateFrame: ardupilotmega.MAV_FRAME_LOCAL_NED,
		TypeMask:        0b0000_111_111_000,
		X:               x,
		Y:               y,
		Z:               -alt,
	})
}

func (a *MAVLinkAutopilot) Loiter() error {
	return a.node.WriteMessageAll(&ardupilotmega.MessageCommandLong{
		TargetSystem:    a.TargetSystem,
		TargetComponent: 1,
		Command:         common.MAV_CMD(ardupilotmega.MAV_CMD_NAV_LOITER_TO_ALT),
		Param1:          5.0,
		Param2:          1.0,
		Param3:          0.0,
		Param4:          0.0,
		Param5:          30,
		Param6:          10,
		Param7:          0,
	})
}

func (a *MAVLinkAutopilot) ReturnToLaunch() error {
	return a.node.WriteMessageAll(&ardupilotmega.MessageCommandLong{
		TargetSystem:    a.TargetSystem,
		TargetComponent: 1,
		Command:         common.MAV_CMD(ardupilotmega.MAV_CMD_NAV_RETURN_TO_LAUNCH),
		Param1:          5.0,
		Param2:          1.0,
		Param3:          0.0,
		Param4:          0.0,
		Param5:          0.0,
		Param6:          0.0,
		Param7:          0,
	})
}

func (a *MAVLinkAutopilot) SetMode(mode ardupilotmega.COPTER_MODE) error {
	return a.node.WriteMessageAll(&ardupilotmega.MessageCommandLong{
		TargetSystem:    a.TargetSystem,
		TargetComponent: 1,
		Command:         common.MAV_CMD(ardupilotmega.MAV_CMD_DO_SET_MODE),
		Param1:          float32(ardupilotmega.MAV_MODE_FLAG_CUSTOM_MODE_ENABLED),
		Param2:          float32(mode),
	})
}

var _ Autopilot = (*MAVLinkAutopilot)(nil)
