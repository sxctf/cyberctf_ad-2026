package proto

import (
	"crypto/sha256"
	"encoding/json"
)

const (
	TypeHello     = "hello"
	TypeWelcome   = "welcome"
	TypeHeartbeat = "heartbeat"
	TypeTelemetry = "telemetry"
	TypeProposal  = "proposal"
	TypeExec      = "exec"
)

const (
	ActionRecon = "recon"
	ActionSteal = "steal"
)

type message string

const (
	hello     message = "hello"
	heartbeat message = "heartbeat"
	proposal  message = "proposal"
	vote      message = "vote"
	exec      message = "exec"
	telemetry message = "telemetry"
	gotoPoint message = "gotoPoint"
)

type Frame struct {
	From int             `json:"from,omitempty"`
	To   int             `json:"to"`
	Type message         `json:"type"`
	Term uint64          `json:"term,omitempty"`
	Data json.RawMessage `json:"data,omitempty"`
}

func (m message) String() string {
	switch m {
	case hello:
		return "hello"
	case heartbeat:
		return "heartbeat"
	case proposal:
		return "proposal"
	case vote:
		return "vote"
	case exec:
		return "exec"
	case telemetry:
		return "telemetry"
	case gotoPoint:
		return "gotoPoint"
	default:
		return ""
	}

}

type Hello struct {
	ID int `json:"id"`
}

type TelemetryWire struct {
	Q       int     `json:"q"`
	R       int     `json:"r"`
	X       float32 `json:"x"`
	Y       float32 `json:"y"`
	Alt     float32 `json:"alt"`
	Yaw     float32 `json:"yaw"`
	Vx      float32 `json:"vx"`
	Vy      float32 `json:"vy"`
	Mode    string  `json:"mode"`
	Armed   bool    `json:"armed"`
	Reached bool    `json:"reached"`
	GPSFix  int     `json:"gps_fix"`
}

type Proposal struct {
	Action  string `json:"action"`
	Q       int    `json:"q"`
	R       int    `json:"r"`
	Term    uint64 `json:"term"`
	Nonce   string `json:"nonce"`
	Terrain string `json:"terrain,omitempty"`
}

func (p Proposal) CanonicalBytes() []byte {
	b, _ := json.Marshal(p)
	return b
}

func (p Proposal) Hash() []byte {
	h := sha256.Sum256(p.CanonicalBytes())
	return h[:]
}
