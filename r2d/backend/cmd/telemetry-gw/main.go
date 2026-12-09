package main

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/Gilfoyle3301/internal/proto"
	"github.com/spf13/cobra"
)

var (
	addr  string
	radio string
)

var rootCmd = &cobra.Command{
	Use:   "telemetry-gw",
	Short: "гейтвей: слушает радио шину и передает кадры на вебсокет",
	Args:  cobra.NoArgs,
	Run:   runGateway,
}

func init() {
	rootCmd.Flags().StringVar(&addr, "addr", ":8081", "address gateway")
	rootCmd.Flags().StringVar(&radio, "radio", "127.0.0.1:9000", "radio address")
}

func runGateway(cmd *cobra.Command, args []string) {
	serv := NewServer()
	radioConn, err := net.Dial("tcp", radio)
	if err != nil {
		slog.Error("gateway: dial radio failed", "radio", radio, "error", err)
		os.Exit(1)
	}
	defer radioConn.Close()
	radioEnc := json.NewEncoder(radioConn)
	if err := radioEnc.Encode(proto.Hello{ID: -13}); err != nil {
		slog.Error("gateway: send hello failed", "id", -13, "error", err)
		os.Exit(1)
	}
	go func() {
		t := time.NewTicker(100 * time.Millisecond)
		defer t.Stop()
		for range t.C {
			packageHub := serv.store.snapshot()
			b, err := json.Marshal(Snapshot{T: time.Now().Unix(), Drones: packageHub})
			if err != nil {
				continue
			}
			serv.hub.broadcast(b)
		}
	}()

	go func() {
		radioDec := json.NewDecoder(radioConn)
		for {
			var radioFrame proto.Frame
			if err := radioDec.Decode(&radioFrame); err != nil {
				if errors.Is(err, io.EOF) {
					slog.Info("radio: сервер закрыл соединение")
					break
				}
				slog.Error("radio: ошибка чтения сообщения", "error", err)
				break
			}
			if radioFrame.Type != proto.TypeTelemetry {
				continue
			}

			var telemetryFrame proto.TelemetryWire
			if err := json.Unmarshal(radioFrame.Data, &telemetryFrame); err != nil {
				slog.Error("radio: не удалось распарсить telemetry",
					"from", radioFrame.From, "error", err)
				continue
			}
			serv.store.put(radioFrame.From, telemetryFrame)
		}

	}()

	slog.Info("запускаем HTTP-сервер", "addr", addr)
	if err := http.ListenAndServe(addr, serv); err != nil {
		slog.Error("HTTP сервер упал", "error", err)
		os.Exit(1)
	}
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		slog.Error("gateway: fatal", "error", err)
		os.Exit(1)
	}
}
