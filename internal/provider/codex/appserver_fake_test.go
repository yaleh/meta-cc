package codex

import (
	"context"
	"io"

	"github.com/yaleh/meta-cc/internal/provider/codex/appserver"
)

// fakeThreadSource is a hand-rolled appserver.ThreadSource: no subprocess,
// no pipes, just direct Go calls. Root-package tests use it to drive the
// Provider facade's dispatch/circuit-breaker/composition paths against a
// real appserver.Backend without a Codex CLI. The appserver package's own
// tests keep an equivalent fake for its internal orchestration.
type fakeThreadSource struct {
	listErr  error
	pages    map[string]appserver.ThreadListResult // keyed by "archived=<bool>,cursor=<cursor>"
	readErr  error
	thread   appserver.Thread
	listCall []appserver.ThreadListParams

	// failOnCursor, when non-nil, makes exactly one ThreadList call whose
	// cursor matches *failOnCursor return failErr instead of the mapped
	// page — used to simulate a page failing partway through a multi-page
	// fetch.
	failOnCursor *string
	failErr      error
	failed       bool
}

func (f *fakeThreadSource) ThreadList(_ context.Context, p appserver.ThreadListParams) (appserver.ThreadListResult, error) {
	f.listCall = append(f.listCall, p)
	if f.listErr != nil {
		return appserver.ThreadListResult{}, f.listErr
	}
	if f.failOnCursor != nil && !f.failed && p.Cursor == *f.failOnCursor {
		f.failed = true
		return appserver.ThreadListResult{}, f.failErr
	}
	archived := false
	if p.Archived != nil {
		archived = *p.Archived
	}
	key := archivedCursorKey(archived, p.Cursor)
	return f.pages[key], nil
}

func (f *fakeThreadSource) ThreadRead(_ context.Context, p appserver.ThreadReadParams) (appserver.ThreadReadResult, error) {
	if f.readErr != nil {
		return appserver.ThreadReadResult{}, f.readErr
	}
	return appserver.ThreadReadResult{Thread: f.thread}, nil
}

func archivedCursorKey(archived bool, cursor string) string {
	if archived {
		return "archived:" + cursor
	}
	return "active:" + cursor
}

type noopCloser struct{ closed bool }

func (c *noopCloser) Close() error { c.closed = true; return nil }

func connectFake(src appserver.ThreadSource, closer io.Closer, err error) appserver.Connector {
	return func(context.Context) (appserver.ThreadSource, io.Closer, error) {
		if err != nil {
			return nil, nil, err
		}
		return src, closer, nil
	}
}
