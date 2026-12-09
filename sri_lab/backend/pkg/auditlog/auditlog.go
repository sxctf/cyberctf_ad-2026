package auditlog

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"nii-portal/pkg/env"
	"nii-portal/pkg/tz"
)

const MaxFileSize int64 = 1 << 20

type Record struct {
	Event    Event  `json:"event"`
	Agent    Agent  `json:"agent"`
	FromHost string `json:"fromhost"`
}

type Event struct {
	DataTime string `json:"datatime"`
	Level    string `json:"level"`
	Result   string `json:"result"`
	Function string `json:"function"`
	User     string `json:"user"`
	Req      string `json:"req"`
	ReqData  string `json:"reqdata"`
}

type Agent struct {
	Name string `json:"name"`
	IP   string `json:"ip"`
	Type string `json:"type"`
}

type Logger struct {
	mu      sync.Mutex
	agent   Agent
	dir     string
	base    string
	path    string
	maxSize int64
	file    *os.File
	size    int64
}

func New(service string) *Logger {
	return NewWithDir(service, env.Get("LOG_DIR", "/app/logs"), MaxFileSize)
}

func NewWithDir(service, dir string, maxSize int64) *Logger {
	if maxSize <= 0 {
		maxSize = MaxFileSize
	}
	host, err := os.Hostname()
	if err != nil || host == "" {
		host = service
	}
	l := &Logger{
		agent: Agent{
			Name: host,
			IP:   localIP(),
			Type: "app",
		},
		dir:     dir,
		base:    service + ".log",
		maxSize: maxSize,
	}
	if dir != "" {
		l.path = filepath.Join(dir, l.base)
		_ = l.openCurrent()
	}
	return l
}

func (l *Logger) Emit(level, result, function, user, req, reqdata, fromhost string) {
	if l == nil {
		return
	}
	rec := Record{
		Event: Event{
			DataTime: time.Now().In(tz.MSK).Format("2006-01-02 15:04:05"),
			Level:    level,
			Result:   result,
			Function: function,
			User:     user,
			Req:      req,
			ReqData:  reqdata,
		},
		Agent:    l.agent,
		FromHost: fromhost,
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(rec); err != nil {
		return
	}
	b := buf.Bytes()

	l.mu.Lock()
	defer l.mu.Unlock()

	_, _ = os.Stdout.Write(b)
	if l.path == "" {
		return
	}
	if l.file == nil {
		if err := l.openCurrent(); err != nil {
			return
		}
	}
	if l.size > 0 && l.size+int64(len(b)) > l.maxSize {
		if err := l.rotate(); err != nil {
			return
		}
	}
	n, err := l.file.Write(b)
	if err == nil {
		l.size += int64(n)
	}
}

func (l *Logger) Close() error {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file == nil {
		return nil
	}
	err := l.file.Close()
	l.file = nil
	return err
}

func (l *Logger) openCurrent() error {
	if err := os.MkdirAll(l.dir, 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return err
	}
	l.file = f
	l.size = info.Size()
	return nil
}

func (l *Logger) rotate() error {
	if l.file != nil {
		_ = l.file.Close()
		l.file = nil
	}
	entries, err := os.ReadDir(l.dir)
	if err != nil {
		return err
	}
	prefix := l.base + "."
	var nums []int
	for _, e := range entries {
		name := e.Name()
		if !strings.HasPrefix(name, prefix) {
			continue
		}
		numStr := strings.TrimPrefix(name, prefix)
		n, err := strconv.Atoi(numStr)
		if err != nil || n < 1 {
			continue
		}
		nums = append(nums, n)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(nums)))
	for _, n := range nums {
		oldPath := filepath.Join(l.dir, fmt.Sprintf("%s.%d", l.base, n))
		newPath := filepath.Join(l.dir, fmt.Sprintf("%s.%d", l.base, n+1))
		if err := os.Rename(oldPath, newPath); err != nil {
			return err
		}
	}
	if _, err := os.Stat(l.path); err == nil {
		if err := os.Rename(l.path, filepath.Join(l.dir, l.base+".1")); err != nil {
			return err
		}
	}
	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	l.file = f
	l.size = 0
	return nil
}

func localIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "127.0.0.1"
	}
	for _, addr := range addrs {
		ipNet, ok := addr.(*net.IPNet)
		if !ok || ipNet.IP == nil || ipNet.IP.IsLoopback() {
			continue
		}
		if v4 := ipNet.IP.To4(); v4 != nil {
			return v4.String()
		}
	}
	return "127.0.0.1"
}
