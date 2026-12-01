// Package stream is the single implementation of the JSONL → normalized
// session-record pipeline and of draining a gojq result iterator.
//
// Both query engines (internal/query/engine for Stage 2 and
// internal/mcp/query/engine for the MCP query tools) keep their own scope/file
// discovery and jq-expression shaping, but they read records and collect jq
// output through this package. Keeping the record stream and the jq runner
// here means the two loops cannot drift apart (they used to, e.g. one path
// normalized records and the other did not).
package stream

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/itchyny/gojq"

	mcerrors "github.com/yaleh/meta-cc/internal/errors"
	"github.com/yaleh/meta-cc/internal/parser"
	"github.com/yaleh/meta-cc/internal/session"
)

// Record is one normalized session record, ready to be handed to jq.
type Record = map[string]interface{}

// MalformedLine selects what Scan does with a line that does not parse as a
// JSON object.
type MalformedLine int

const (
	// MalformedError aborts the scan with a line-numbered error. This is the
	// zero value, so strict callers need not set it explicitly.
	MalformedError MalformedLine = iota
	// MalformedSkip ignores the line and keeps scanning.
	MalformedSkip
)

// Options controls Scan and ReadFile. The zero value is strict (MalformedError)
// and unbounded (MaxRecords=0).
type Options struct {
	// Malformed selects the behavior for unparsable lines.
	Malformed MalformedLine
	// MaxRecords caps how many normalized records are emitted (0 = unlimited).
	MaxRecords int
}

// Scan reads filepath line by line through the shared session-file filter
// (parser.StrategyDefault, which truncates inline base64 image payloads),
// unmarshals each line as a JSON object, and calls fn for every record the
// session normalizer produces. Returning false from fn stops the scan.
//
// ctx may be nil (= context.Background); when it is cancelled the scan stops
// and returns ctx.Err(). A nil fn is treated as "collect nothing" and must not
// be used; callers that want a slice should use ReadFile.
func Scan(ctx context.Context, filepath string, opts Options, fn func(Record) bool) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if fn == nil {
		return fmt.Errorf("stream.Scan: nil record callback")
	}

	file, err := os.Open(filepath)
	if err != nil {
		return err
	}
	defer file.Close()

	r := bufio.NewReader(file)
	normalizer := session.NewNormalizer()
	lineNum := 0
	emitted := 0

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		rawLine, skipped, readErr := parser.ReadLineFiltered(r, parser.StrategyDefault)
		trimmed := bytes.TrimSpace(rawLine)

		if !skipped && len(trimmed) > 0 {
			lineNum++
			var record Record
			if err := json.Unmarshal(trimmed, &record); err != nil {
				if opts.Malformed == MalformedError {
					return fmt.Errorf("invalid JSON at line %d: %w", lineNum, err)
				}
			} else {
				for _, normalized := range normalizer.NormalizeRecord(record) {
					if opts.MaxRecords > 0 && emitted >= opts.MaxRecords {
						return nil
					}
					if !fn(normalized) {
						return nil
					}
					emitted++
				}
			}
		}

		if readErr == io.EOF {
			return nil
		}
		if readErr != nil {
			return fmt.Errorf("error reading file %s: %w", filepath, readErr)
		}
	}
}

// ReadFile collects every normalized record from filepath into a slice, using
// the same pipeline as Scan. It is the array-shaped entry point for callers
// that need the whole file (Stage 2 preflight and whole-file jq execution).
func ReadFile(filepath string, opts Options) ([]interface{}, error) {
	var records []interface{}
	err := Scan(context.Background(), filepath, opts, func(record Record) bool {
		records = append(records, record)
		return true
	})
	if err != nil {
		return nil, err
	}
	return records, nil
}

// ReadJSONL parses in-memory JSONL data into one value per non-empty line.
//
// Unlike Scan/ReadFile it neither opens a file nor runs the session
// normalizer: callers use it when records are already shaped (for example an
// entries array re-encoded as JSONL for a jq post-filter) and only need the
// values that a jq query runs against. Errors carry the same line-numbered
// message as Scan and wrap mcerrors.ErrParseError.
func ReadJSONL(jsonlData string) ([]interface{}, error) {
	trimmed := strings.TrimSpace(jsonlData)
	if trimmed == "" {
		return nil, nil
	}

	lines := strings.Split(trimmed, "\n")
	records := make([]interface{}, 0, len(lines))
	for lineNum, line := range lines {
		if line == "" {
			continue
		}
		var value interface{}
		if err := json.Unmarshal([]byte(line), &value); err != nil {
			return nil, fmt.Errorf("invalid JSON at line %d: %w", lineNum+1, mcerrors.ErrParseError)
		}
		records = append(records, value)
	}
	return records, nil
}

// Drain collects every value produced by iter into dst. When limit > 0 it
// stops once dst holds limit values and reports truncated=true; otherwise it
// runs the iterator to exhaustion.
//
// A jq runtime error (an error value yielded by the iterator) is passed to
// onError. A nil onError skips it; a non-nil error from onError aborts the
// drain and is returned. This is the one place both engines' gojq
// Run/Next/limit loops live.
func Drain(iter gojq.Iter, dst []interface{}, limit int, onError func(error) error) ([]interface{}, bool, error) {
	for {
		if limit > 0 && len(dst) >= limit {
			return dst, true, nil
		}

		value, ok := iter.Next()
		if !ok {
			return dst, false, nil
		}

		if runErr, isErr := value.(error); isErr {
			if onError != nil {
				if err := onError(runErr); err != nil {
					return dst, false, err
				}
			}
			continue
		}

		dst = append(dst, value)

		if limit > 0 && len(dst) >= limit {
			return dst, true, nil
		}
	}
}
