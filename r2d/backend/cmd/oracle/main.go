package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"log"
	"log/slog"
	"net"
	"os"

	"github.com/Gilfoyle3301/internal/oracle"
	"github.com/Gilfoyle3301/internal/proto"
	"github.com/Gilfoyle3301/internal/sign"
)

type request struct {
	Op        string         `json:"op"`
	Token     string         `json:"token,omitempty"`
	Flag      string         `json:"flag,omitempty"`
	Sector    string         `json:"sector,omitempty"`
	Proposal  proto.Proposal `json:"proposal"`
	Signature sign.Signature `json:"signature"`
}

var auditLog = slog.New(slog.NewJSONHandler(os.Stdout, nil))

func audit(conn net.Conn, op, user, result string, attrs ...any) {
	args := []any{
		"result", result,
		"function", op,
		"user", user,
		"req", op,
		"fromhost", conn.RemoteAddr().String(),
	}
	args = append(args, attrs...)
	auditLog.Info("service event", args...)
}

func main() {
	addr := flag.String("addr", "127.0.0.1:9100", "listen address")
	flag.Parse()

	nonceSeed := os.Getenv("NONCE_SEED")
	if nonceSeed == "" {
		nonceSeed = "kollektiv-2.0-seed"
	}
	var ns sign.NonceSource = sign.BuggyNonceSource{Secret: []byte(nonceSeed)}
	log.Println("oracle: vulnerable nonce source")

	orc, err := oracle.Open(ns, os.Getenv("STATE_PATH"))
	if err != nil {
		log.Fatal(err)
	}

	darkHex := os.Getenv("DARK_HEX")
	if darkHex == "" {
		darkHex = "hex_q42_r-17"
	}
	if demoFlag := os.Getenv("DEMO_FLAG"); demoFlag != "" {
		if err := orc.PlaceFlag(darkHex, "demo-owner-token-0000", demoFlag); err != nil {
			log.Fatal(err)
		}
	}

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("oracle listening on %s", *addr)

	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}
		go serve(conn, orc, darkHex)
	}
}

func serve(conn net.Conn, orc *oracle.Oracle, darkHex string) {
	defer conn.Close()
	sc := bufio.NewScanner(conn)
	sc.Buffer(make([]byte, 0, 1<<20), 1<<20)
	enc := json.NewEncoder(conn)

	for sc.Scan() {
		var req request
		if err := json.Unmarshal(sc.Bytes(), &req); err != nil {
			_ = enc.Encode(map[string]string{"error": "bad json"})
			continue
		}
		switch req.Op {
		case "pubkey":
			_ = enc.Encode(orc.PublicKey())
		case "sign":
			rec, err := orc.SignScan(req.Proposal)
			if err != nil {
				_ = enc.Encode(map[string]string{"error": err.Error()})
				continue
			}
			_ = enc.Encode(rec)
		case "archive":
			_ = enc.Encode(orc.Archive())
		case "steal":
			flagVal, err := orc.Steal(req.Proposal, req.Signature)
			if err != nil {
				audit(conn, req.Op, "anonymous", "Failed", "sector", req.Sector)
				_ = enc.Encode(map[string]string{"error": err.Error()})
				continue
			}
			audit(conn, req.Op, "anonymous", "Success", "q", req.Proposal.Q, "r", req.Proposal.R)
			_ = enc.Encode(map[string]string{"flag": flagVal})
		case "flag_put":
			if len(req.Token) < 16 || len(req.Token) > 128 {
				audit(conn, req.Op, "owner", "Failed")
				_ = enc.Encode(map[string]string{"error": "invalid token"})
				continue
			}
			sector := req.Sector
			if sector == "" {
				sector = darkHex
			}
			if req.Flag == "" || len(req.Flag) > 512 {
				audit(conn, req.Op, "owner", "Failed", "sector", sector)
				_ = enc.Encode(map[string]string{"error": "invalid flag"})
				continue
			}
			if err := orc.PlaceFlag(sector, req.Token, req.Flag); err != nil {
				audit(conn, req.Op, "owner", "Failed", "sector", sector)
				_ = enc.Encode(map[string]string{"error": "storage failure"})
				continue
			}
			audit(conn, req.Op, "owner", "Success", "sector", sector)
			_ = enc.Encode(map[string]bool{"ok": true})
		case "flag_get":
			if len(req.Token) < 16 || len(req.Token) > 128 {
				audit(conn, req.Op, "owner", "Failed")
				_ = enc.Encode(map[string]string{"error": "invalid token"})
				continue
			}
			sector := req.Sector
			if sector == "" {
				sector = darkHex
			}
			flags := orc.FlagsForToken(sector, req.Token)
			audit(conn, req.Op, "owner", "Success", "sector", sector, "count", len(flags))
			_ = enc.Encode(map[string]any{"flags": flags})
		default:
			_ = enc.Encode(map[string]string{"error": "unknown op"})
		}
	}
}
