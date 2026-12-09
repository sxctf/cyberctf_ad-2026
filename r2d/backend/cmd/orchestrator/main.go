package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"os"
	"strconv"
	"strings"

	"github.com/Gilfoyle3301/internal/proto"
	"github.com/Gilfoyle3301/internal/world"
	"github.com/spf13/cobra"
)

var ErrorUnknownSector = fmt.Errorf("Unable to explore an unknown sector")
var ErrorDarkSectorReconDenied = fmt.Errorf("sector is dark: recon denied, entry only via signed steal")

var (
	radioAddr string
	id        int
	stdinMode bool
)

var rootCmd = &cobra.Command{
	Use:   "orchestrator",
	Short: "Исполнитель миссий роя: узел эфира, гоняет дроны через radio",
	Args:  cobra.NoArgs,
	Run:   runOrchestrator,
}

func init() {
	rootCmd.Flags().StringVar(&radioAddr, "radio", "127.0.0.1:9000", "radio address")
	rootCmd.Flags().IntVar(&id, "id", 100, "orchestrator node id in the airwaves")
	rootCmd.Flags().BoolVar(&stdinMode, "stdin", false, "построчный режим из stdin вместо TUI")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		slog.Error("orchestrator: fatal", "error", err)
		os.Exit(1)
	}
}

var ErrorNotImplement error = fmt.Errorf("steal ещё не реализован: нужен путь подписи oracle (шаг 5)")

func runOrchestrator(cmd *cobra.Command, args []string) {
	conn, err := net.Dial("tcp", radioAddr)
	if err != nil {
		slog.Error("orchestrator: dial radio failed", "radio", radioAddr, "error", err)
		os.Exit(1)
	}
	defer conn.Close()

	enc := json.NewEncoder(conn)
	if err := enc.Encode(proto.Hello{ID: id}); err != nil {
		slog.Error("orchestrator: send hello failed", "id", id, "error", err)
		os.Exit(1)
	}
	slog.Info("orchestrator online", "id", id, "radio", radioAddr)

	w := world.Seeded()

	if stdinMode {
		go readLoop(conn)
		stdinLoop(enc, w)
		return
	}

	runTUI(conn, enc, w, id, radioAddr)
}

func Mission(enc *json.Encoder, w *world.World, droneID int, action string, q, r int) error {
	var mode ACTION_MODE
	if err := mode.UnmarshalText([]byte(action)); err != nil {
		return err
	}
	s, ok := w.Sector(q, r)
	if !ok {
		return ErrorUnknownSector
	}

	if s.Dark && action != proto.ActionSteal {
		return ErrorDarkSectorReconDenied
	}
	p := proto.Proposal{
		Action:  action,
		Q:       q,
		R:       r,
		Terrain: s.Terrain,
	}
	data, err := json.Marshal(p)
	if err != nil {
		return fmt.Errorf("marshal proposal: %w", err)
	}

	if err := enc.Encode(proto.Frame{To: droneID, Type: proto.TypeExec, Data: data}); err != nil {
		return fmt.Errorf("send exec: %w", err)
	}
	slog.Info("orchestrator: mission sent", "to", droneID, "action", action, "q", q, "r", r)
	return nil
}

func readLoop(conn net.Conn) {
	dec := json.NewDecoder(conn)
	for {
		var f proto.Frame
		if err := dec.Decode(&f); err != nil {
			slog.Info("orchestrator: radio connection closed", "error", err)
			return
		}

		slog.Debug("orchestrator recv frame", "type", f.Type, "from", f.From)
	}
}

func stdinLoop(enc *json.Encoder, w *world.World) {
	slog.Info("orchestrator trigger (temp)", "usage", "recon|steal <droneID> <q> <r>")
	sc := bufio.NewScanner(os.Stdin)

	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) == 0 {
			continue
		}
		switch fields[0] {
		case "recon":
			if len(fields) != 4 {
				slog.Warn("usage: recon <droneID> <q> <r>")
				continue
			}
			droneID, err := strconv.Atoi(fields[1])
			if err != nil {
				slog.Warn("usage: recon <droneID>")
				continue
			}
			q, err := strconv.Atoi(fields[2])
			if err != nil {
				slog.Warn("usage: recon <q>")
				continue
			}
			r, err := strconv.Atoi(fields[3])
			if err != nil {
				slog.Warn("usage: recon <r>")
				continue
			}
			if err := Mission(enc, w, droneID, proto.ActionRecon, q, r); err != nil {
				slog.Error("recon failed", "error", err)
				continue
			}

		case "steal":
			slog.Warn(ErrorNotImplement.Error())
		default:
			slog.Warn("неизвестная команда", "cmd", fields[0], "known", "recon,steal")
		}
	}
	if err := sc.Err(); err != nil {
		slog.Error("orchestrator: stdin read failed", "error", err)
	}
}
