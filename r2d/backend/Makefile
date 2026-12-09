.PHONY: all build test vet run-oracle run-radio run-sim run-orch clean

BIN := bin
CMDS := radio oracle simulator agent telemetry-gw orchestrator
GOFLAGS := -buildvcs=false

all: build

build:
	@mkdir -p $(BIN)
	@for c in $(CMDS); do \
		echo "build $$c"; \
		go build $(GOFLAGS) -o $(BIN)/$$c ./cmd/$$c || exit 1; \
	done

test:
	go test $(GOFLAGS) ./...

vet:
	go vet $(GOFLAGS) ./...

run-oracle: ; go run ./cmd/oracle
run-radio:  ; go run ./cmd/radio
run-sim:    ; go run ./cmd/simulator
run-orch:   ; go run ./cmd/orchestrator

clean:
	rm -rf $(BIN)
