package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"os"
	"time"

	"github.com/Gilfoyle3301/internal/autopilot"
	"github.com/Gilfoyle3301/internal/proto"
	"github.com/spf13/cobra"
)

var (
	id     int
	radio  string
	mav    string
	sysid  int
	oracle string
)

var rootCmd = &cobra.Command{
	Use:   "agent",
	Short: "Бортовой агент дрона: мост radio <-> автопилот (MAVLink/SITL)",
	Args:  cobra.NoArgs,
	Run:   runAgent,
}

func init() {
	rootCmd.Flags().IntVar(&id, "id", 1, "drone id")
	rootCmd.Flags().StringVar(&radio, "radio", "127.0.0.1:9000", "radio address")
	rootCmd.Flags().StringVar(&mav, "mav", "", "MAVLink endpoint (обязателен, напр. tcp:127.0.0.1:5760)")
	rootCmd.Flags().IntVar(&sysid, "sysid", 1, "target sysid борта (для -mav)")
	rootCmd.Flags().StringVar(&oracle, "oracle", "127.0.0.1:9100", "oracle address")
}

func runAgent(cmd *cobra.Command, args []string) {

	if mav == "" {
		slog.Error("agent: --mav обязателен (напр. tcp:127.0.0.1:5760)")
		os.Exit(1)
	}
	m := autopilot.NewMAVLink(mav, byte(sysid))
	if err := m.Connect(); err != nil {
		slog.Error("agent: mavlink connect failed", "endpoint", mav, "sysid", sysid, "error", err)
		os.Exit(1)
	}
	var ap autopilot.Autopilot = m

	conn, err := net.DialTimeout("tcp", radio, 5*time.Second)
	if err != nil {
		slog.Error("agent: dial radio failed", "radio", radio, "error", err)
		os.Exit(1)
	}
	defer conn.Close()
	slog.Info("agent online", "id", id, "radio", radio, "autopilot", "mavlink")

	enc := json.NewEncoder(conn)
	if err := enc.Encode(proto.Hello{ID: id}); err != nil {
		slog.Error("agent: send hello failed", "id", id, "error", err)
		os.Exit(1)
	}

	go func() {
		t := time.NewTicker(time.Second)
		defer t.Stop()
		var term uint64 = 1
		for range t.C {
			tm := ap.Telemetry()
			if err := enc.Encode(proto.Frame{To: 0, Type: proto.TypeHeartbeat, Term: term}); err != nil {
				slog.Warn("agent: heartbeat send failed, stopping", "error", err)
				return
			}
			w, err := json.Marshal(toWire(&tm))
			if err != nil {
				slog.Error("agent: marshal telemetry failed, skipping tick", "error", err)
				continue
			}
			if err := enc.Encode(proto.Frame{From: id, To: 0, Type: proto.TypeTelemetry, Data: w}); err != nil {
				slog.Warn("agent: telemetry send failed, stopping", "error", err)
				return
			}
			slog.Info("agent heartbeat", "term", term, "q", tm.Q, "r", tm.R, "mode", tm.Mode)
			term++
		}
	}()

	dec := json.NewDecoder(conn)
	for {
		var f proto.Frame
		if err := dec.Decode(&f); err != nil {
			slog.Info("agent: radio connection closed", "error", err)
			return
		}
		handle(f, ap, oracle)
	}

}

func main() {
	if err := rootCmd.Execute(); err != nil {
		slog.Error("agent: fatal", "error", err)
		os.Exit(1)
	}
}

func handle(f proto.Frame, ap autopilot.Autopilot, oracleAddr string) {
	switch f.Type {
	case proto.TypeExec:
		var p proto.Proposal
		if err := json.Unmarshal(f.Data, &p); err != nil {
			slog.Error("agent: bad exec payload", "from", f.From, "error", err)
			return
		}
		slog.Info("agent exec mission", "action", p.Action, "q", p.Q, "r", p.R)
		if err := ap.GoTo(p.Q, p.R); err != nil {
			slog.Error("agent: mission rejected", "error", err)
			return
		}
		if p.Action == proto.ActionRecon {
			if err := signRecon(oracleAddr, p); err != nil {
				slog.Error("agent: oracle sign failed", "error", err)
			}
		}
	default:
		slog.Debug("agent recv frame", "type", f.Type, "from", f.From)
	}
}

func signRecon(oracleAddr string, p proto.Proposal) error {
	if oracleAddr == "" {
		return fmt.Errorf("oracle address is empty")
	}
	conn, err := net.DialTimeout("tcp", oracleAddr, 5*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(10 * time.Second)); err != nil {
		return err
	}
	if err := json.NewEncoder(conn).Encode(map[string]any{"op": "sign", "proposal": p}); err != nil {
		return err
	}
	var response struct {
		Error string `json:"error"`
	}
	if err := json.NewDecoder(conn).Decode(&response); err != nil {
		return err
	}
	if response.Error != "" {
		return fmt.Errorf("oracle: %s", response.Error)
	}
	return nil
}

func toWire(tm *autopilot.Telemetry) proto.TelemetryWire {
	return proto.TelemetryWire{
		Q:       tm.Q,
		R:       tm.R,
		X:       tm.X,
		Y:       tm.Y,
		Alt:     tm.Alt,
		Yaw:     tm.Yaw,
		Vx:      tm.Vx,
		Vy:      tm.Vy,
		Mode:    tm.Mode,
		Armed:   tm.Armed,
		Reached: tm.Reached,
		GPSFix:  tm.GPSFix,
	}
}
