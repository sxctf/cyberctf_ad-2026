package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
	"net"
	"os"
	"time"

	"github.com/Gilfoyle3301/internal/proto"
	"github.com/Gilfoyle3301/internal/world"
	"github.com/spf13/cobra"
)

var (
	oracle string
	period int
)

var rootCmd = &cobra.Command{
	Use:   "simulator",
	Short: "Симулятор: формирует гексы мира",
	Args:  cobra.NoArgs,
	Run:   runSimulator,
}

func init() {
	rootCmd.Flags().StringVar(&oracle, "oracle", "127.0.0.1:9100", "oracle address")
	rootCmd.Flags().IntVar(&period, "period", 10, "")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		slog.Error("Simulator : fatal", "error", err)
		os.Exit(1)
	}
}

func runSimulator(cmd *cobra.Command, args []string) {

	w := world.Seeded()

	conn, err := net.Dial("tcp", oracle)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	enc := json.NewEncoder(conn)
	sc := bufio.NewScanner(conn)
	sc.Buffer(make([]byte, 0, 1<<20), 1<<20)
	log.Printf("simulator -> oracle %s, period %d", oracle, period)

	var term uint64
	tick := time.NewTicker(time.Duration(period) * time.Second)
	defer tick.Stop()
	i := 0
	for range tick.C {
		term++
		terr := world.Terrains[i%len(world.Terrains)]
		q := i % len(world.Terrains)
		i++
		p := proto.Proposal{
			Action:  proto.ActionRecon,
			Q:       q,
			R:       3,
			Term:    term,
			Nonce:   fmt.Sprintf("n%d", term),
			Terrain: terr,
		}
		if err := enc.Encode(map[string]any{"op": "sign", "proposal": p}); err != nil {
			log.Printf("sign send: %v", err)
			return
		}
		if !sc.Scan() {
			log.Printf("oracle closed")
			return
		}
		w.MarkExplored(q, 3)
		log.Printf("signed recon term=%d terrain=%s", term, terr)
	}
}
