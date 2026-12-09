package main

import (
	"encoding/json"
	"log/slog"
	"net"
	"os"
	"sync"

	"github.com/Gilfoyle3301/internal/proto"
	"github.com/spf13/cobra"
)

type drone struct {
	id     int
	conn   net.Conn
	outbox chan proto.Frame
}

var (
	listenAddr string

	dronesMu sync.RWMutex
	drones   = map[int]*drone{}
)

var rootCmd = &cobra.Command{
	Use:   "radio",
	Short: "Эфир роя: TCP-ретранслятор кадров между агентами дронов",
	Args:  cobra.NoArgs,
	Run:   runRadio,
}

func init() {
	rootCmd.Flags().StringVar(&listenAddr, "addr", ":9000", "listen address")
}

func runRadio(cmd *cobra.Command, args []string) {
	listener, err := net.Listen("tcp", listenAddr)
	if err != nil {
		slog.Error("radio: listen failed", "addr", listenAddr, "error", err)
		os.Exit(1)
	}
	slog.Info("radio listening", "addr", listenAddr)

	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}
		go handleDrone(conn)
	}
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		slog.Error("radio: fatal", "error", err)
		os.Exit(1)
	}
}

func handleDrone(conn net.Conn) {
	in := json.NewDecoder(conn)

	var hello proto.Hello
	if err := in.Decode(&hello); err != nil {
		conn.Close()
		return
	}

	d := &drone{id: hello.ID, conn: conn, outbox: make(chan proto.Frame, 128)}

	dronesMu.Lock()
	if existing, ok := drones[hello.ID]; ok {
		existing.conn.Close()
	}
	drones[hello.ID] = d
	dronesMu.Unlock()
	slog.Info("drone connected", "id", hello.ID)

	go d.sendLoop()
	d.outbox <- proto.Frame{To: hello.ID, Type: proto.TypeWelcome}

	for {
		var frame proto.Frame
		if err := in.Decode(&frame); err != nil {
			break
		}
		frame.From = hello.ID
		route(frame)
	}

	dronesMu.Lock()
	if current, ok := drones[hello.ID]; ok && current == d {
		delete(drones, hello.ID)
	}
	dronesMu.Unlock()
	close(d.outbox)
	conn.Close()
	slog.Info("drone disconnected", "id", hello.ID)
}

func (d *drone) sendLoop() {
	out := json.NewEncoder(d.conn)
	for frame := range d.outbox {
		_ = out.Encode(frame)
	}
}

func route(frame proto.Frame) {
	dronesMu.RLock()
	defer dronesMu.RUnlock()
	for id, d := range drones {
		if id == frame.From {
			continue
		}
		if frame.To == 0 || frame.To == id {
			select {
			case d.outbox <- frame:
			default:
			}
		}
	}
}
