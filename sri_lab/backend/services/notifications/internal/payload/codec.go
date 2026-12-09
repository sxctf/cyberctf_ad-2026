package payload

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"time"
	"unicode/utf8"

	"nii-portal/pkg/events"
	"nii-portal/pkg/ids"
)

var ErrInvalid = errors.New("invalid payload")

const MaxSize = 8 << 10

type Event struct {
	Type       string
	Booking    *events.Booking
	Experiment *events.Experiment
}

type PayloadCodec interface {
	Decode(eventType string, raw []byte) (*Event, error)
}

func New() PayloadCodec { return StrictCodec{} }

var (
	labIDRe    = regexp.MustCompile(`^[a-z0-9-]{3,48}$`)
	usernameRe = regexp.MustCompile(`^[A-Za-z0-9_.-]{3,32}$`)
)

type StrictCodec struct{}

func (StrictCodec) Decode(eventType string, raw []byte) (*Event, error) {
	if len(raw) == 0 || len(raw) > MaxSize {
		return nil, fmt.Errorf("%w: size must be 1..%d bytes", ErrInvalid, MaxSize)
	}
	if !utf8.Valid(raw) {
		return nil, fmt.Errorf("%w: not UTF-8", ErrInvalid)
	}
	switch eventType {
	case events.BookingCreated, events.BookingCancelled:
		var b events.Booking
		if err := decodeStrict(raw, &b); err != nil {
			return nil, err
		}
		if err := validBooking(&b); err != nil {
			return nil, err
		}
		return &Event{Type: eventType, Booking: &b}, nil
	case events.ExperimentCompleted:
		var e events.Experiment
		if err := decodeStrict(raw, &e); err != nil {
			return nil, err
		}
		if err := validExperiment(&e); err != nil {
			return nil, err
		}
		return &Event{Type: eventType, Experiment: &e}, nil
	}
	return nil, fmt.Errorf("%w: unknown event_type %q", ErrInvalid, eventType)
}

func decodeStrict(raw []byte, dst any) error {
	if t := bytes.TrimLeft(raw, " \t\r\n"); len(t) == 0 || t[0] != '{' {
		return fmt.Errorf("%w: JSON object expected", ErrInvalid)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return fmt.Errorf("%w: trailing data after JSON object", ErrInvalid)
	}
	return nil
}

func validBooking(b *events.Booking) error {
	switch {
	case !ids.Valid(b.BookingID):
		return fmt.Errorf("%w: booking_id", ErrInvalid)
	case !labIDRe.MatchString(b.LabID):
		return fmt.Errorf("%w: lab_id", ErrInvalid)
	case !text(b.LabName, 1, 128):
		return fmt.Errorf("%w: lab_name", ErrInvalid)
	case b.StartTime.IsZero() || b.EndTime.IsZero() || !b.EndTime.After(b.StartTime) || b.EndTime.Sub(b.StartTime) > 24*time.Hour:
		return fmt.Errorf("%w: start_time/end_time", ErrInvalid)
	case !usernameRe.MatchString(b.OwnerUsername):
		return fmt.Errorf("%w: owner_username", ErrInvalid)
	}
	return nil
}

func validExperiment(e *events.Experiment) error {
	switch {
	case !ids.Valid(e.ExperimentID):
		return fmt.Errorf("%w: experiment_id", ErrInvalid)
	case e.LabID != "" && !labIDRe.MatchString(e.LabID):
		return fmt.Errorf("%w: lab_id", ErrInvalid)
	case !text(e.Title, 1, 128):
		return fmt.Errorf("%w: title", ErrInvalid)
	case !usernameRe.MatchString(e.OwnerUsername):
		return fmt.Errorf("%w: owner_username", ErrInvalid)
	}
	return nil
}

func text(s string, min, max int) bool {
	n := utf8.RuneCountInString(s)
	return n >= min && n <= max
}
