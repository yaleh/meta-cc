package transport

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"

	"github.com/yaleh/meta-cc/internal/parser"
)

// MaxRequestLineBytes bounds a single JSON-RPC request frame read from stdin.
//
// The raw bufio.Scanner this replaced capped a token at an implicit 64 KiB, and
// crossing that cap made Scan() return false — which ended the read loop and
// terminated the whole server, so one oversized frame (a large tools/call
// argument blob, or a long tool result echoed back in a request) was a shutdown
// trigger instead of a rejected request. The bound is explicit here: generous
// enough for real frames, still finite so a malformed or hostile peer can never
// make the reader grow without bound. Crossing it is handled per-request in
// ServeRequests, never as a shutdown condition.
const MaxRequestLineBytes = 64 * 1024 * 1024

// ServeRequests runs the JSON-RPC read loop over r, dispatching every complete
// frame to handler until r reaches EOF. It returns a non-nil error only for a
// genuine terminal read failure on r: an oversized frame is answered with a
// JSON-RPC error and the loop keeps serving, because terminating the server on
// one bad request is precisely the defect this loop exists to avoid.
//
// maxLineBytes caps a single frame. It is a parameter rather than a direct read
// of MaxRequestLineBytes so tests can exercise the oversized-frame path without
// materialising a MaxRequestLineBytes-long line.
func ServeRequests(r io.Reader, maxLineBytes int, handler Handler) error {
	reader := bufio.NewReader(r)
	for {
		line, err := parser.ReadLineBounded(reader, maxLineBytes)

		if errors.Is(err, parser.ErrLineTooLong) {
			// A per-request rejection, not a terminal condition — this is the
			// defect the raw bufio.Scanner carried, where crossing its implicit
			// 64 KiB cap ended the read loop and killed the server.
			//
			// The offending line is deliberately NOT drained: ReadLineBounded
			// checks its cap only after appending a whole ReadSlice chunk, and
			// ReadSlice returns through the '\n' when it finds one, so the over-
			// long line may already be fully consumed. Discarding "to the next
			// newline" would therefore swallow the next legitimate frame. When
			// the read did stop mid-line, the tail is simply read back as the
			// next line and rejected by DispatchRequest's parse-error path —
			// noisy, but it can never drop a real request.
			slog.Error("JSON-RPC request exceeds maximum line length",
				"error", err.Error(),
				"error_type", "request_too_long",
				"max_line_bytes", maxLineBytes,
			)
			WriteError(nil, -32600, fmt.Sprintf("Request too large: exceeds %d bytes", maxLineBytes))
			continue
		}
		if err != nil && !errors.Is(err, io.EOF) {
			// A genuine read error on stdin is terminal, the same as it was
			// through bufio.Scanner.Err() before this loop was rewritten.
			return err
		}

		// Blank lines are skipped, including the empty tail an input ending in
		// '\n' produces: the previous scanner loop emitted no token for that
		// tail either, and a mid-stream blank line was only ever a spurious
		// -32700 parse error. io.EOF still carries the stream's final,
		// newline-less line (if any), so process it before stopping.
		if trimmed := bytes.TrimRight(line, "\r\n"); len(trimmed) > 0 {
			DispatchRequest(trimmed, handler)
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
	}
}

// DispatchRequest parses one JSON-RPC frame and hands it to handler. A frame
// that is not valid JSON is answered with a parse error and dropped, exactly as
// the previous scanner-based loop did.
func DispatchRequest(line []byte, handler Handler) {
	var req JSONRPCRequest
	if err := json.Unmarshal(line, &req); err != nil {
		slog.Error("failed to parse JSON-RPC request",
			"error", err.Error(),
			"error_type", "parse_error",
			"input_length", len(line),
		)
		WriteError(nil, -32700, "Parse error")
		return
	}

	handler(req)
}
