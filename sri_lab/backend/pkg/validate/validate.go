package validate

import (
	"math"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	"nii-portal/pkg/tz"
)

var bookingTimeLayouts = []string{
	time.RFC3339Nano,
	time.RFC3339,
	"2006-01-02T15:04:05",
	"2006-01-02T15:04",
}

func TimeString(field, s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, status.Errorf(codes.InvalidArgument, "%s is required", field)
	}
	for _, layout := range bookingTimeLayouts {

		if t, err := time.ParseInLocation(layout, s, tz.MSK); err == nil {
			return t.UTC().Truncate(time.Minute), nil
		}
	}
	return time.Time{}, status.Errorf(codes.InvalidArgument,
		"%s: expected RFC3339 or YYYY-MM-DDTHH:MM", field)
}

func Text(field, s string, min, max int) error {
	n := utf8.RuneCountInString(s)
	if !utf8.ValidString(s) || n < min || n > max {
		return status.Errorf(codes.InvalidArgument, "%s: %d..%d characters", field, min, max)
	}
	for _, r := range s {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return status.Errorf(codes.InvalidArgument, "%s: control characters are not allowed", field)
		}
	}
	return nil
}

func Time(field string, ts *timestamppb.Timestamp) (time.Time, error) {
	if ts == nil {
		return time.Time{}, status.Errorf(codes.InvalidArgument, "%s is required", field)
	}
	if err := ts.CheckValid(); err != nil {
		return time.Time{}, status.Errorf(codes.InvalidArgument, "%s: invalid timestamp", field)
	}
	return ts.AsTime().UTC().Truncate(time.Millisecond), nil
}

func Finite(field string, v, limit float64) error {
	if math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v) > limit {
		return status.Errorf(codes.InvalidArgument, "%s: finite number up to %g", field, limit)
	}
	return nil
}
