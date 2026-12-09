package main

import (
	"fmt"
	"log/slog"
	"strconv"
)

type ACTION_MODE uint64

const (
	ACTION_MODE_RECON = iota
	ACTION_MODE_STEAL
)

var value_to_label_ACTION_MODE = map[ACTION_MODE]string{
	ACTION_MODE_RECON: "recon",
	ACTION_MODE_STEAL: "steal",
}

var label_to_value_ACTION_MODE = map[string]ACTION_MODE{
	"recon": ACTION_MODE_RECON,
	"steal": ACTION_MODE_STEAL,
}

func (a ACTION_MODE) MarshalText() ([]byte, error) {
	if name, ok := value_to_label_ACTION_MODE[a]; ok {
		return []byte(name), nil
	}
	return []byte(strconv.Itoa(int(a))), nil

}

func (a *ACTION_MODE) UnmarshalText(text []byte) error {
	if value, ok := label_to_value_ACTION_MODE[string(text)]; ok {
		*a = value
	} else {
		return fmt.Errorf("invalid label '%s'", text)
	}
	return nil
}

func (a ACTION_MODE) String() string {
	val, err := a.MarshalText()
	if err != nil {
		slog.Error("ACTION MODE ERROR", "method string", err)
	}
	return string(val)
}
