package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Gilfoyle3301/internal/proto"
	"github.com/Gilfoyle3301/internal/world"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

func newTestModel() *model {
	w := world.Seeded()
	enc := json.NewEncoder(&bytes.Buffer{})
	ti := textinput.New()
	blink := ti.Focus()
	return newModel(enc, w, 101, "127.0.0.1:9000", ti, blink)
}

func sendTelemetry(t *testing.T, m *model, id int, tw proto.TelemetryWire) {
	t.Helper()
	data, err := json.Marshal(tw)
	if err != nil {
		t.Fatal(err)
	}
	m.onFrame(proto.Frame{From: id, Type: proto.TypeTelemetry, Data: data})
}

func TestTelemetryLines(t *testing.T) {
	m := newTestModel()
	sendTelemetry(t, m, 1, proto.TelemetryWire{X: 150, Y: 30, Alt: 10, Mode: "COPTER_MODE_GUIDED", Armed: true, GPSFix: 6})
	if !strings.Contains(strings.Join(m.out, "\n"), "борт #1 в эфире") {
		t.Fatalf("нет события появления борта: %q", m.out)
	}
	view := m.View()
	if !strings.Contains(view, "#1 GUIDED") || !strings.Contains(view, "pos=(15,3)") || !strings.Contains(view, "ТРД-1") {
		t.Fatalf("нет телеметрии/банера в view: %q", view)
	}
}

func TestTelemetryNoSpam(t *testing.T) {
	m := newTestModel()
	tw := proto.TelemetryWire{X: 10, Y: 0, Alt: 5, Mode: "COPTER_MODE_GUIDED", Armed: true, GPSFix: 6}
	sendTelemetry(t, m, 1, tw)
	n := len(m.out)
	sendTelemetry(t, m, 1, tw)
	sendTelemetry(t, m, 1, tw)
	if len(m.out) != n {
		t.Fatalf("кадры телеметрии плодят строки: %d -> %d", n, len(m.out))
	}
	tw.X = 40
	sendTelemetry(t, m, 1, tw)
	if len(m.out) != n {
		t.Fatalf("смена данных тоже не должна писать в лог")
	}
	if !strings.Contains(m.View(), "pos=(4,0)") {
		t.Fatalf("view не обновился на новые координаты")
	}
}

func TestExecRecon(t *testing.T) {
	m := newTestModel()
	m.exec("recon 1 15 3")
	joined := strings.Join(m.out, "\n")
	if !strings.Contains(joined, "recon: борт 1 → (15,3)") {
		t.Fatalf("нет подтверждения миссии: %q", joined)
	}
	m.exec("recon 1")
	if !strings.Contains(m.errLine, "recon <droneID> <q> <r>") {
		t.Fatalf("нет usage при неверных аргументах: %q", m.errLine)
	}
	m.exec("recon 1 42 -17")
	if !strings.Contains(m.errLine, "sector is dark") {
		t.Fatalf("тёмный сектор не отбился в errLine: %q", m.errLine)
	}
}

func TestHistory(t *testing.T) {
	m := newTestModel()
	m.input.SetValue("status")
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m.input.SetValue("recon 1 15 3")
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if len(m.history) != 2 {
		t.Fatalf("история: %d записей, ждал 2", len(m.history))
	}
	m.Update(tea.KeyMsg{Type: tea.KeyUp})
	if m.input.Value() != "recon 1 15 3" {
		t.Fatalf("KeyUp не восстановил последнюю команду: %q", m.input.Value())
	}
	m.Update(tea.KeyMsg{Type: tea.KeyUp})
	if m.input.Value() != "status" {
		t.Fatalf("KeyUp не восстановил предыдущую: %q", m.input.Value())
	}
	m.Update(tea.KeyMsg{Type: tea.KeyUp})
	if m.input.Value() != "status" {
		t.Fatalf("KeyUp на границе сдвинул лишнее: %q", m.input.Value())
	}
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	if m.input.Value() != "recon 1 15 3" {
		t.Fatalf("KeyDown не сдвинул вперёд: %q", m.input.Value())
	}
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	if m.input.Value() != "" {
		t.Fatalf("KeyDown не очистил: %q", m.input.Value())
	}
}

func TestExecStatusAndUnknown(t *testing.T) {
	m := newTestModel()
	m.exec("status")
	if !strings.Contains(strings.Join(m.out, "\n"), "нет бортов") {
		t.Fatalf("нет пустого статуса")
	}
	sendTelemetry(t, m, 1, proto.TelemetryWire{X: 0, Y: 0, Alt: 0, Mode: "COPTER_MODE_STABILIZE", GPSFix: 6})
	m.out = nil
	m.exec("status")
	if !strings.Contains(strings.Join(m.out, "\n"), "#1") {
		t.Fatalf("нет борта в статусе")
	}
	m.exec("foo")
	if !strings.Contains(m.errLine, "?: foo") {
		t.Fatalf("нет временной ошибки на неизвестную команду: %q", m.errLine)
	}
}
