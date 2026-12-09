package filter

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"

	resultsv1 "nii-portal/gen/go/nii/results/v1"
)

var ErrInvalid = errors.New("invalid filter")

type FilterBuilder interface {
	BuildSearch(scope Scope, params map[string]any) (any, error)
}

func New() FilterBuilder { return newFilterBuilder() }

type Scope struct {
	OwnerID          string
	PublicVisibility int32
}

func (s Scope) orBranches() bson.A {
	return bson.A{
		bson.D{{Key: "visibility", Value: s.PublicVisibility}},
		bson.D{{Key: "owner_id", Value: s.OwnerID}},
	}
}

func (s Scope) doc() bson.D { return bson.D{{Key: "$or", Value: s.orBranches()}} }

func (b StrictFilterBuilder) BuildSearch(scope Scope, params map[string]any) (any, error) {
	f, err := b.Build(params)
	if err != nil {
		return nil, err
	}
	if len(f) == 0 {
		return scope.doc(), nil
	}
	return bson.D{{Key: "$and", Value: bson.A{scope.doc(), f}}}, nil
}

type kind int

const (
	kString kind = iota
	kEnum
	kUint
	kPrefix
)

type field struct {
	column string
	kind   kind
	enum   map[string]int32
	maxLen int
}

var (
	statusEnum = map[string]int32{
		"PLANNED":   int32(resultsv1.ExperimentStatus_EXPERIMENT_STATUS_PLANNED),
		"RUNNING":   int32(resultsv1.ExperimentStatus_EXPERIMENT_STATUS_RUNNING),
		"COMPLETED": int32(resultsv1.ExperimentStatus_EXPERIMENT_STATUS_COMPLETED),
		"FAILED":    int32(resultsv1.ExperimentStatus_EXPERIMENT_STATUS_FAILED),
	}
	visibilityEnum = map[string]int32{
		"PUBLIC":  int32(resultsv1.Visibility_VISIBILITY_PUBLIC),
		"PRIVATE": int32(resultsv1.Visibility_VISIBILITY_PRIVATE),
	}

	fields = map[string]field{
		"status":       {column: "status", kind: kEnum, enum: statusEnum},
		"visibility":   {column: "visibility", kind: kEnum, enum: visibilityEnum},
		"lab_id":       {column: "lab_id", kind: kString, maxLen: 64},
		"tag":          {column: "tags", kind: kString, maxLen: 32},
		"owner":        {column: "owner_username", kind: kString, maxLen: 32},
		"title_prefix": {column: "title", kind: kPrefix, maxLen: 128},
		"min_samples":  {column: "sample_count", kind: kUint},
	}
)

const maxUint = 1_000_000

var safeText = regexp.MustCompile(`^[^\x00-\x1f]*$`)

type StrictFilterBuilder struct{}

func (StrictFilterBuilder) Build(params map[string]any) (bson.D, error) {
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	out := bson.D{}
	for _, k := range keys {
		if strings.HasPrefix(k, "$") || strings.ContainsAny(k, ".\x00") {
			return nil, fmt.Errorf("%w: operator or path keys are not allowed: %q", ErrInvalid, k)
		}
		f, ok := fields[k]
		if !ok {
			return nil, fmt.Errorf("%w: unknown field %q", ErrInvalid, k)
		}
		e, err := f.build(k, params[k])
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, nil
}

func (f field) build(key string, v any) (bson.E, error) {
	switch f.kind {
	case kString, kPrefix:
		s, err := scalarString(key, v, f.maxLen)
		if err != nil {
			return bson.E{}, err
		}
		if f.kind == kPrefix {
			return bson.E{Key: f.column, Value: primitive.Regex{Pattern: "^" + regexp.QuoteMeta(s)}}, nil
		}
		return bson.E{Key: f.column, Value: s}, nil
	case kEnum:
		s, err := scalarString(key, v, 32)
		if err != nil {
			return bson.E{}, err
		}
		n, ok := f.enum[strings.ToUpper(s)]
		if !ok {
			return bson.E{}, fmt.Errorf("%w: %s: unsupported value %q", ErrInvalid, key, s)
		}
		return bson.E{Key: f.column, Value: n}, nil
	case kUint:
		n, err := scalarUint(key, v)
		if err != nil {
			return bson.E{}, err
		}
		return bson.E{Key: f.column, Value: bson.D{{Key: "$gte", Value: n}}}, nil
	}
	return bson.E{}, fmt.Errorf("%w: %s", ErrInvalid, key)
}

func scalarString(key string, v any, maxLen int) (string, error) {
	s, ok := v.(string)
	if !ok {
		return "", fmt.Errorf("%w: %s must be a string", ErrInvalid, key)
	}
	if s == "" || !utf8.ValidString(s) || utf8.RuneCountInString(s) > maxLen || !safeText.MatchString(s) {
		return "", fmt.Errorf("%w: %s: 1..%d printable characters", ErrInvalid, key, maxLen)
	}
	return s, nil
}

func scalarUint(key string, v any) (int32, error) {
	x, ok := v.(float64)
	if !ok {
		return 0, fmt.Errorf("%w: %s must be a number", ErrInvalid, key)
	}
	if math.IsNaN(x) || math.IsInf(x, 0) || x != math.Trunc(x) || x < 0 || x > maxUint {
		return 0, fmt.Errorf("%w: %s: integer 0..%d", ErrInvalid, key, maxUint)
	}
	return int32(x), nil
}
