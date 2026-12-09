package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"net"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Gilfoyle3301/internal/autopilot"
	"github.com/Gilfoyle3301/internal/proto"
	"github.com/Gilfoyle3301/internal/world"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type frameMsg struct{ f proto.Frame }
type connClosedMsg struct{ err error }
type tickMsg time.Time

type droneEntry struct {
	t    proto.TelemetryWire
	seen time.Time
	beat time.Time
}

type model struct {
	enc        *json.Encoder
	w          *world.World
	selfID     int
	radio      string
	drones     map[int]*droneEntry
	input      textinput.Model
	focusBlink tea.Cmd
	out        []string
	history    []string
	histIdx    int
	errLine    string
	errUntil   time.Time
}

var (
	styBanner  = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("62")).Padding(0, 1)
	styOk      = lipgloss.NewStyle().Foreground(lipgloss.Color("46"))
	styErr     = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	styEvt     = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	styModeGui = lipgloss.NewStyle().Foreground(lipgloss.Color("46"))
	styModeRTL = lipgloss.NewStyle().Foreground(lipgloss.Color("227"))
	styModeOth = lipgloss.NewStyle().Foreground(lipgloss.Color("250"))
	styArmOn   = lipgloss.NewStyle().Foreground(lipgloss.Color("46")).Bold(true)
	styArmOff  = lipgloss.NewStyle().Foreground(lipgloss.Color("243"))
)

func shortMode(mode string) string {
	return strings.TrimPrefix(mode, "COPTER_MODE_")
}

func hexOf(t proto.TelemetryWire) (int, int) {
	return int(math.Round(float64(t.X / autopilot.MetersPerHex))),
		int(math.Round(float64(t.Y / autopilot.MetersPerHex)))
}

func droneLine(id int, t proto.TelemetryWire) string {
	modeSty := styModeOth
	m := shortMode(t.Mode)
	switch m {
	case "STABILIZE", "":
	case "RTL":
		modeSty = styModeRTL
	default:
		modeSty = styModeGui
	}
	armSty := styArmOff
	arm := "disarm"
	if t.Armed {
		armSty = styArmOn
		arm = "armed"
	}
	q, r := hexOf(t)
	v := math.Sqrt(float64(t.Vx*t.Vx + t.Vy*t.Vy))
	s := fmt.Sprintf("#%d %s %s alt=%.1f pos=(%d,%d) v=%.1f gps=%d",
		id, modeSty.Render(m), armSty.Render(arm), t.Alt, q, r, v, t.GPSFix)
	if t.Reached {
		s += " ✓на цели"
	}
	return s
}

func newModel(enc *json.Encoder, w *world.World, selfID int, radio string, ti textinput.Model, blink tea.Cmd) *model {
	return &model{
		enc:        enc,
		w:          w,
		selfID:     selfID,
		radio:      radio,
		drones:     map[int]*droneEntry{},
		input:      ti,
		focusBlink: blink,
	}
}

func (m *model) sortedIDs() []int {
	ids := make([]int, 0, len(m.drones))
	for id := range m.drones {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	return ids
}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m *model) Init() tea.Cmd {
	return tea.Batch(tea.ClearScreen, m.focusBlink, tickCmd())
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		return m, nil
	case tickMsg:
		return m, tickCmd()
	case frameMsg:
		m.onFrame(msg.f)
		return m, m.flush()
	case connClosedMsg:
		m.out = append(m.out, styErr.Render(fmt.Sprintf("эфир закрыт: %v", msg.err)))
		return m, tea.Batch(m.flush(), tea.Quit)
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC:
			return m, tea.Quit
		case tea.KeyEnter:
			line := strings.TrimSpace(m.input.Value())
			m.input.SetValue("")
			if line == "" {
				return m, nil
			}
			m.history = append(m.history, line)
			if len(m.history) > 100 {
				m.history = m.history[len(m.history)-100:]
			}
			m.histIdx = -1
			m.exec(line)
			return m, m.flush()
		case tea.KeyUp:
			if len(m.history) == 0 || m.histIdx >= len(m.history)-1 {
				return m, nil
			}
			m.histIdx++
			m.input.SetValue(m.history[len(m.history)-1-m.histIdx])
			return m, nil
		case tea.KeyDown:
			if m.histIdx < 0 {
				return m, nil
			}
			m.histIdx--
			if m.histIdx >= 0 {
				m.input.SetValue(m.history[len(m.history)-1-m.histIdx])
			} else {
				m.input.SetValue("")
			}
			return m, nil
		}
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m *model) View() string {
	var b strings.Builder
	b.WriteString(styBanner.Render("ТРД-1 · Терминал разведывательных дронов · эфир " + m.radio))
	b.WriteByte('\n')
	if time.Now().Before(m.errUntil) {
		b.WriteString(m.errLine)
		b.WriteByte('\n')
	}
	for _, id := range m.sortedIDs() {
		d := m.drones[id]
		line := droneLine(id, d.t)
		if time.Since(d.seen) > 5*time.Second {
			line = styErr.Render(line + " [нет телеметрии >5с]")
		}
		b.WriteString(line)
		b.WriteByte('\n')
	}
	b.WriteString(m.input.View())
	return b.String()
}

func (m *model) flush() tea.Cmd {
	if len(m.out) == 0 {
		return nil
	}
	cmds := make([]tea.Cmd, 0, len(m.out))
	for _, l := range m.out {
		cmds = append(cmds, tea.Println(l))
	}
	m.out = nil
	return tea.Batch(cmds...)
}

func (m *model) onFrame(f proto.Frame) {
	switch f.Type {
	case proto.TypeTelemetry:
		var t proto.TelemetryWire
		if err := json.Unmarshal(f.Data, &t); err != nil {
			return
		}
		m.onTelemetry(f.From, t)
	case proto.TypeHeartbeat:
		if d, ok := m.drones[f.From]; ok {
			d.beat = time.Now()
		} else {
			m.drones[f.From] = &droneEntry{beat: time.Now()}
		}
	case proto.TypeHello, proto.TypeWelcome:
	default:
		m.out = append(m.out, styEvt.Render(fmt.Sprintf("эфир: %s от #%d", f.Type, f.From)))
	}
}

func (m *model) onTelemetry(id int, t proto.TelemetryWire) {
	if _, ok := m.drones[id]; !ok {
		m.drones[id] = &droneEntry{t: t, seen: time.Now()}
		m.out = append(m.out, styOk.Render(fmt.Sprintf("борт #%d в эфире", id)))
		return
	}
	m.drones[id].t = t
	m.drones[id].seen = time.Now()
}

func (m *model) exec(line string) {
	fields := strings.Fields(line)
	switch fields[0] {
	case "recon":
		if len(fields) != 4 {
			m.errLine = styErr.Render("recon <droneID> <q> <r>")
			m.errUntil = time.Now().Add(3 * time.Second)
			return
		}
		droneID, err1 := strconv.Atoi(fields[1])
		q, err2 := strconv.Atoi(fields[2])
		r, err3 := strconv.Atoi(fields[3])
		if err1 != nil || err2 != nil || err3 != nil {
			m.errLine = styErr.Render("recon <droneID> <q> <r>")
			m.errUntil = time.Now().Add(3 * time.Second)
			return
		}
		if err := Mission(m.enc, m.w, droneID, proto.ActionRecon, q, r); err != nil {
			m.errLine = styErr.Render(fmt.Sprintf("recon: %v", err))
			m.errUntil = time.Now().Add(3 * time.Second)
			return
		}
		m.out = append(m.out, styOk.Render(fmt.Sprintf("recon: борт %d → (%d,%d)", droneID, q, r)))
	case "steal":
		m.errLine = styErr.Render(ErrorNotImplement.Error())
		m.errUntil = time.Now().Add(3 * time.Second)
	case "status":
		if len(m.drones) == 0 {
			m.out = append(m.out, "нет бортов в эфире")
			return
		}
		ids := make([]int, 0, len(m.drones))
		for id := range m.drones {
			ids = append(ids, id)
		}
		sort.Ints(ids)
		for _, id := range ids {
			d := m.drones[id]
			line := droneLine(id, d.t)
			if time.Since(d.seen) > 5*time.Second {
				line = styErr.Render(line + " [нет телеметрии >5с]")
			}
			m.out = append(m.out, line)
		}
	default:
		m.errLine = styErr.Render(fmt.Sprintf("?: %s (recon|steal|status)", fields[0]))
		m.errUntil = time.Now().Add(3 * time.Second)
	}
}

func runTUI(conn net.Conn, enc *json.Encoder, w *world.World, selfID int, radioAddr string) {
	logFile, err := os.OpenFile("orchestrator.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err == nil {
		defer logFile.Close()
		slog.SetDefault(slog.New(slog.NewTextHandler(logFile, nil)))
	}

	ti := textinput.New()
	ti.Placeholder = "recon 1 15 3"
	ti.Prompt = "> "
	ti.CharLimit = 128
	blink := ti.Focus()

	p := tea.NewProgram(newModel(enc, w, selfID, radioAddr, ti, blink))

	go func() {
		dec := json.NewDecoder(conn)
		for {
			var f proto.Frame
			if err := dec.Decode(&f); err != nil {
				p.Send(connClosedMsg{err: err})
				return
			}
			p.Send(frameMsg{f: f})
		}
	}()

	if _, err := p.Run(); err != nil {
		slog.Error("orchestrator: cli", "error", err)
	}
}
