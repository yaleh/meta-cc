package sessiontools

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestMarshalQueryResult_EncodesValue(t *testing.T) {
	out, err := marshalQueryResult(map[string]interface{}{"files": 3, "ok": true}, nil)
	if err != nil {
		t.Fatalf("marshalQueryResult returned error: %v", err)
	}
	var got map[string]interface{}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("output is not valid JSON (%q): %v", out, err)
	}
	if got["files"] != float64(3) || got["ok"] != true {
		t.Fatalf("round-trip mismatch: %#v", got)
	}
}

func TestMarshalQueryResult_PropagatesDelegateError(t *testing.T) {
	want := errors.New("delegate failed")
	out, err := marshalQueryResult(map[string]interface{}{"ignored": true}, want)
	if !errors.Is(err, want) {
		t.Fatalf("expected delegate error %v, got %v", want, err)
	}
	if out != "" {
		t.Fatalf("expected empty output on delegate error, got %q", out)
	}
}

func TestMarshalQueryResult_WrapsMarshalError(t *testing.T) {
	out, err := marshalQueryResult(make(chan int), nil)
	if err == nil {
		t.Fatal("expected marshal error for unmarshalable value")
	}
	if !strings.Contains(err.Error(), "failed to marshal result") {
		t.Fatalf("expected wrapped message, got %v", err)
	}
	var unsupported *json.UnsupportedTypeError
	if !errors.As(err, &unsupported) {
		t.Fatalf("expected wrapped *json.UnsupportedTypeError, got %T: %v", err, err)
	}
	if out != "" {
		t.Fatalf("expected empty output on marshal error, got %q", out)
	}
}
