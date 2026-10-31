package stream

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/itchyny/gojq"
)

func writeJSONL(t *testing.T, lines ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "session.jsonl")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	return path
}

func TestScan_NormalizesRecords(t *testing.T) {
	path := writeJSONL(t,
		`{"timestamp":"2026-06-14T06:00:00Z","type":"session_meta","payload":{"id":"s","cwd":"/tmp"}}`,
		`{"timestamp":"2026-06-14T06:00:01Z","type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"hi"}]}}`,
		`{"timestamp":"2026-06-14T06:00:02Z","type":"response_item","payload":{"type":"function_call","name":"exec_command","call_id":"c1","arguments":"{}"}}`,
	)

	var records []Record
	err := Scan(context.Background(), path, Options{}, func(rec Record) bool {
		records = append(records, rec)
		return true
	})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	// session_meta is not a queryable turn; the normalizer yields the user
	// message and the tool_use record.
	if len(records) != 2 {
		t.Fatalf("expected 2 normalized records, got %d", len(records))
	}
	if records[0]["type"] != "user" {
		t.Errorf("expected first record type=user, got %v", records[0]["type"])
	}
	if records[1]["type"] != "assistant" {
		t.Errorf("expected second record type=assistant, got %v", records[1]["type"])
	}
}

func TestScan_MalformedLinePolicy(t *testing.T) {
	path := writeJSONL(t,
		`{"type":"user","sessionId":"s"}`,
		`not json`,
		`{"type":"assistant","sessionId":"s"}`,
	)

	err := Scan(context.Background(), path, Options{}, func(Record) bool { return true })
	if err == nil || !strings.Contains(err.Error(), "invalid JSON at line 2") {
		t.Fatalf("MalformedError should report the offending line, got %v", err)
	}

	var seen int
	err = Scan(context.Background(), path, Options{Malformed: MalformedSkip}, func(Record) bool {
		seen++
		return true
	})
	if err != nil {
		t.Fatalf("MalformedSkip should not error, got %v", err)
	}
	if seen != 2 {
		t.Errorf("expected 2 records around the malformed line, got %d", seen)
	}
}

func TestScan_MaxRecords(t *testing.T) {
	path := writeJSONL(t,
		`{"type":"user","sessionId":"s"}`,
		`{"type":"assistant","sessionId":"s"}`,
		`{"type":"user","sessionId":"s"}`,
	)

	var seen int
	err := Scan(context.Background(), path, Options{MaxRecords: 2}, func(Record) bool {
		seen++
		return true
	})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if seen != 2 {
		t.Errorf("expected MaxRecords to cap at 2, got %d", seen)
	}
}

func TestScan_ContextCancellation(t *testing.T) {
	path := writeJSONL(t,
		`{"type":"user","sessionId":"s"}`,
		`{"type":"assistant","sessionId":"s"}`,
	)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := Scan(ctx, path, Options{}, func(Record) bool { return true })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestReadFile_CollectsSameRecords(t *testing.T) {
	path := writeJSONL(t,
		`{"type":"user","sessionId":"s"}`,
		`{"type":"assistant","sessionId":"s"}`,
	)

	records, err := ReadFile(path, Options{})
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if len(records) != 2 {
		t.Fatalf("expected 2 records, got %d", len(records))
	}
}

func TestDrain_LimitAndTruncated(t *testing.T) {
	query, err := gojq.Parse(".[] | .n")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	code, err := gojq.Compile(query)
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	input := []interface{}{
		map[string]interface{}{"n": 1},
		map[string]interface{}{"n": 2},
		map[string]interface{}{"n": 3},
	}

	all, truncated, err := Drain(code.Run(input), nil, 0, nil)
	if err != nil {
		t.Fatalf("Drain: %v", err)
	}
	if truncated {
		t.Error("unlimited drain must not report truncated")
	}
	if len(all) != 3 {
		t.Fatalf("expected 3 values, got %d", len(all))
	}

	limited, truncated, err := Drain(code.Run(input), nil, 2, nil)
	if err != nil {
		t.Fatalf("Drain limit: %v", err)
	}
	if !truncated {
		t.Error("expected truncated=true when limit is reached")
	}
	if len(limited) != 2 {
		t.Errorf("expected 2 values, got %d", len(limited))
	}
}

func TestDrain_ErrorPolicy(t *testing.T) {
	query, err := gojq.Parse(".[] | .n")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	code, err := gojq.Compile(query)
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	input := []interface{}{
		map[string]interface{}{"n": 1},
		"not-an-object",
		map[string]interface{}{"n": 2},
	}

	skipErrors, _, err := Drain(code.Run(input), nil, 0, nil)
	if err != nil {
		t.Fatalf("nil onError should skip jq errors, got %v", err)
	}
	if len(skipErrors) != 2 {
		t.Errorf("expected values around the erroring input, got %d", len(skipErrors))
	}

	sentinel := errors.New("jq failed")
	_, _, err = Drain(code.Run(input), nil, 0, func(error) error { return sentinel })
	if !errors.Is(err, sentinel) {
		t.Errorf("expected onError's error to abort the drain, got %v", err)
	}
}
