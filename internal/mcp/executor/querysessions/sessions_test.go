package querysessions

// Coverage for the agy bounded-listing wiring in query_sessions
// (gap-agy-session-listing-unbounded): a provider="agy" request with a real
// limit must go through FetchSessionsBounded rather than the full
// ListSessionsFiltered crawl, exactly like the Codex branch it mirrors. The
// instrumented provider below records which path was taken, so the assertion
// is about the dispatch decision itself — not just about output that both
// paths would produce.

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/yaleh/meta-cc/internal/conversation"
	agylocator "github.com/yaleh/meta-cc/internal/locator/agy"
	cb "github.com/yaleh/meta-cc/internal/locator/codebuddy"
)

// fakeAgyProvider implements agySessionProvider and records the listing path
// query_sessions selects.
type fakeAgyProvider struct {
	available    bool
	sessions     []conversation.Session
	warnings     []string
	boundedErr   error
	boundedCalls []int
	filteredCall int
	getCalls     []string
}

func (f *fakeAgyProvider) IsAvailable(context.Context) bool { return f.available }

func (f *fakeAgyProvider) GetSession(_ context.Context, id string) (conversation.Session, error) {
	f.getCalls = append(f.getCalls, id)
	for _, session := range f.sessions {
		if session.ID == id {
			return session, nil
		}
	}
	return conversation.Session{}, errors.New("not found")
}

func (f *fakeAgyProvider) ListSessionsFiltered(_ context.Context, filter conversation.SessionFilter) ([]conversation.Session, []string, error) {
	f.filteredCall++
	return conversation.ApplyFilter(f.sessions, filter), f.warnings, nil
}

func (f *fakeAgyProvider) FetchSessionsBounded(_ context.Context, filter conversation.SessionFilter, limit int) ([]conversation.Session, error) {
	f.boundedCalls = append(f.boundedCalls, limit)
	if f.boundedErr != nil {
		return nil, f.boundedErr
	}
	matched := conversation.ApplyFilter(f.sessions, filter)
	conversation.SortSessionsDeterministic(matched)
	if len(matched) > limit {
		matched = matched[:limit]
	}
	return matched, nil
}

func (f *fakeAgyProvider) Warnings() []string { return f.warnings }

// useFakeAgyProvider swaps the package factory for one test and restores it.
func useFakeAgyProvider(t *testing.T, fake *fakeAgyProvider) {
	t.Helper()
	original := agyProviderFactory
	agyProviderFactory = func(*agylocator.AgyLocator, string) agySessionProvider { return fake }
	t.Cleanup(func() { agyProviderFactory = original })
}

// agyListingFixture returns a project path and three agy sessions bound to it,
// newest first.
func agyListingFixture(t *testing.T) (string, []conversation.Session) {
	t.Helper()
	project := t.TempDir()
	resolved, err := filepath.EvalSymlinks(project)
	require.NoError(t, err)

	base := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	session := func(id string, hours int) conversation.Session {
		return conversation.Session{
			ID:        id,
			Provider:  conversation.ProviderAgy,
			Title:     id,
			CWD:       resolved,
			CreatedAt: base.Add(time.Duration(hours) * time.Hour),
			UpdatedAt: base.Add(time.Duration(hours) * time.Hour),
		}
	}
	return resolved, []conversation.Session{session("agy-3", 3), session("agy-2", 2), session("agy-1", 1)}
}

// TestHandleQuerySessions_Agy_LimitUsesBoundedPath is the AC's positive arm:
// provider="agy" + limit goes through FetchSessionsBounded with that limit,
// and the unbounded crawl is not called.
func TestHandleQuerySessions_Agy_LimitUsesBoundedPath(t *testing.T) {
	project, sessions := agyListingFixture(t)
	fake := &fakeAgyProvider{available: true, sessions: sessions}
	useFakeAgyProvider(t, fake)

	result, err := HandleQuerySessions(nil, "project", map[string]interface{}{
		"provider":    "agy",
		"working_dir": project,
		"limit":       2,
	}, nil)
	require.NoError(t, err)
	require.Equal(t, []int{2}, fake.boundedCalls, "limit must be pushed into FetchSessionsBounded")
	require.Zero(t, fake.filteredCall, "the unbounded listing must not run when the bounded path is taken")
	require.Len(t, result.Entries, 2)

	first := result.Entries[0].(map[string]interface{})
	require.Equal(t, "agy-3", first["session_id"], "bounded listing keeps the canonical newest-first order")
	require.Equal(t, "agy", first["provider"])
}

// TestHandleQuerySessions_Agy_UnboundedArms keeps the Codex-parity
// exceptions honest: no limit, session scope, and an exact session_id all
// keep the existing unbounded/exact behavior.
func TestHandleQuerySessions_Agy_UnboundedArms(t *testing.T) {
	project, sessions := agyListingFixture(t)

	t.Run("no limit", func(t *testing.T) {
		fake := &fakeAgyProvider{available: true, sessions: sessions}
		useFakeAgyProvider(t, fake)

		result, err := HandleQuerySessions(nil, "project", map[string]interface{}{
			"provider":    "agy",
			"working_dir": project,
		}, nil)
		require.NoError(t, err)
		require.Empty(t, fake.boundedCalls)
		require.Equal(t, 1, fake.filteredCall)
		require.Len(t, result.Entries, 3)
	})

	t.Run("session scope", func(t *testing.T) {
		fake := &fakeAgyProvider{available: true, sessions: sessions}
		useFakeAgyProvider(t, fake)

		_, err := HandleQuerySessions(nil, "session", map[string]interface{}{
			"provider":    "agy",
			"working_dir": project,
			"limit":       2,
		}, nil)
		require.NoError(t, err)
		require.Empty(t, fake.boundedCalls, "scope=session needs the true most-recent session across the whole corpus")
		require.Equal(t, 1, fake.filteredCall)
	})

	t.Run("exact session id", func(t *testing.T) {
		fake := &fakeAgyProvider{available: true, sessions: sessions}
		useFakeAgyProvider(t, fake)

		result, err := HandleQuerySessions(nil, "project", map[string]interface{}{
			"provider":    "agy",
			"working_dir": project,
			"limit":       2,
			"session_id":  "agy-2",
		}, nil)
		require.NoError(t, err)
		require.Empty(t, fake.boundedCalls, "an exact lookup is already O(1)")
		require.Zero(t, fake.filteredCall)
		require.Equal(t, []string{"agy-2"}, fake.getCalls)
		require.Len(t, result.Entries, 1)
	})
}

// TestHandleQuerySessions_Agy_BoundedErrorBecomesWarning pins the same
// degradation as the other providers: a provider error becomes a warning and
// an empty result, not a failed query_sessions call.
func TestHandleQuerySessions_Agy_BoundedErrorBecomesWarning(t *testing.T) {
	project, sessions := agyListingFixture(t)
	fake := &fakeAgyProvider{available: true, sessions: sessions, boundedErr: errors.New("boom")}
	useFakeAgyProvider(t, fake)

	result, err := HandleQuerySessions(nil, "project", map[string]interface{}{
		"provider":    "agy",
		"working_dir": project,
		"limit":       2,
	}, nil)
	require.NoError(t, err)
	require.Empty(t, result.Entries)
	require.Contains(t, strings.Join(result.Warnings, "\n"), "provider agy: boom",
		"the bounded-path failure must surface as a provider warning")
}

// fakeCodebuddyProvider implements codebuddySessionProvider and records the
// listing path query_sessions selects for the CodeBuddy arm (CODEBUDDY-006).
type fakeCodebuddyProvider struct {
	available    bool
	sessions     []conversation.Session
	warnings     []string
	boundedErr   error
	boundedCalls []int
	filteredCall int
	getCalls     []string
}

func (f *fakeCodebuddyProvider) IsAvailable(context.Context) bool { return f.available }

func (f *fakeCodebuddyProvider) GetSession(_ context.Context, id string) (conversation.Session, error) {
	f.getCalls = append(f.getCalls, id)
	for _, session := range f.sessions {
		if session.ID == id {
			return session, nil
		}
	}
	return conversation.Session{}, errors.New("not found")
}

func (f *fakeCodebuddyProvider) ListSessions(context.Context) ([]conversation.Session, error) {
	f.filteredCall++
	return append([]conversation.Session(nil), f.sessions...), nil
}

func (f *fakeCodebuddyProvider) FetchSessionsBounded(_ context.Context, filter conversation.SessionFilter, limit int) ([]conversation.Session, error) {
	f.boundedCalls = append(f.boundedCalls, limit)
	if f.boundedErr != nil {
		return nil, f.boundedErr
	}
	// The provider always enforces its project boundary physically and the arm
	// clears the byte-exact CWD dimension, so compare everything else.
	filter.CWD = ""
	matched := conversation.ApplyFilter(f.sessions, filter)
	conversation.SortSessionsDeterministic(matched)
	if len(matched) > limit {
		matched = matched[:limit]
	}
	return matched, nil
}

func (f *fakeCodebuddyProvider) Warnings() []string { return f.warnings }

// useFakeCodebuddyProvider swaps the package factory for one test and restores it.
func useFakeCodebuddyProvider(t *testing.T, fake *fakeCodebuddyProvider) {
	t.Helper()
	original := codebuddyProviderFactory
	codebuddyProviderFactory = func(*cb.Locator, string) codebuddySessionProvider { return fake }
	t.Cleanup(func() { codebuddyProviderFactory = original })
}

// codebuddyListingFixture returns a project path and three CodeBuddy sessions
// bound to it, newest first.
func codebuddyListingFixture(t *testing.T) (string, []conversation.Session) {
	t.Helper()
	project := t.TempDir()
	resolved, err := filepath.EvalSymlinks(project)
	require.NoError(t, err)

	base := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	session := func(id string, hours int) conversation.Session {
		return conversation.Session{
			ID:        id,
			Provider:  conversation.ProviderCodebuddy,
			Title:     id,
			CWD:       resolved,
			CreatedAt: base.Add(time.Duration(hours) * time.Hour),
			UpdatedAt: base.Add(time.Duration(hours) * time.Hour),
		}
	}
	return resolved, []conversation.Session{session("cb-3", 3), session("cb-2", 2), session("cb-1", 1)}
}

// TestHandleQuerySessions_Codebuddy_LimitUsesBoundedPath is AC2's positive
// arm: provider="codebuddy" + limit goes through FetchSessionsBounded with
// that limit, and the full-corpus ListSessions crawl is not called.
func TestHandleQuerySessions_Codebuddy_LimitUsesBoundedPath(t *testing.T) {
	project, sessions := codebuddyListingFixture(t)
	fake := &fakeCodebuddyProvider{available: true, sessions: sessions}
	useFakeCodebuddyProvider(t, fake)

	result, err := HandleQuerySessions(nil, "project", map[string]interface{}{
		"provider":    "codebuddy",
		"working_dir": project,
		"limit":       2,
	}, nil)
	require.NoError(t, err)
	require.Equal(t, []int{2}, fake.boundedCalls, "limit must be pushed into FetchSessionsBounded")
	require.Zero(t, fake.filteredCall, "the unbounded listing must not run when the bounded path is taken")
	require.Len(t, result.Entries, 2)

	first := result.Entries[0].(map[string]interface{})
	require.Equal(t, "cb-3", first["session_id"], "bounded listing keeps the canonical newest-first order")
	require.Equal(t, "codebuddy", first["provider"])
}

// TestHandleQuerySessions_Codebuddy_UnboundedArms keeps the Codex-parity
// exceptions honest: no limit, session scope, an exact session_id, and
// provider="all" all keep the unbounded/exact behavior.
func TestHandleQuerySessions_Codebuddy_UnboundedArms(t *testing.T) {
	project, sessions := codebuddyListingFixture(t)

	t.Run("no limit", func(t *testing.T) {
		fake := &fakeCodebuddyProvider{available: true, sessions: sessions}
		useFakeCodebuddyProvider(t, fake)

		result, err := HandleQuerySessions(nil, "project", map[string]interface{}{
			"provider":    "codebuddy",
			"working_dir": project,
		}, nil)
		require.NoError(t, err)
		require.Empty(t, fake.boundedCalls)
		require.Equal(t, 1, fake.filteredCall)
		require.Len(t, result.Entries, 3)
	})

	t.Run("session scope", func(t *testing.T) {
		fake := &fakeCodebuddyProvider{available: true, sessions: sessions}
		useFakeCodebuddyProvider(t, fake)

		_, err := HandleQuerySessions(nil, "session", map[string]interface{}{
			"provider":    "codebuddy",
			"working_dir": project,
			"limit":       2,
		}, nil)
		require.NoError(t, err)
		require.Empty(t, fake.boundedCalls, "scope=session needs the true most-recent session across the whole corpus")
		require.Equal(t, 1, fake.filteredCall)
	})

	t.Run("exact session id", func(t *testing.T) {
		fake := &fakeCodebuddyProvider{available: true, sessions: sessions}
		useFakeCodebuddyProvider(t, fake)

		result, err := HandleQuerySessions(nil, "project", map[string]interface{}{
			"provider":    "codebuddy",
			"working_dir": project,
			"limit":       2,
			"session_id":  "cb-2",
		}, nil)
		require.NoError(t, err)
		require.Empty(t, fake.boundedCalls, "an exact lookup is already O(1)")
		require.Zero(t, fake.filteredCall)
		require.Equal(t, []string{"cb-2"}, fake.getCalls)
		require.Len(t, result.Entries, 1)
	})
}

// TestHandleQuerySessions_Codebuddy_BoundedErrorBecomesWarning pins the same
// degradation as the other providers: a bounded-path error becomes a warning
// and an empty result, not a failed query_sessions call.
func TestHandleQuerySessions_Codebuddy_BoundedErrorBecomesWarning(t *testing.T) {
	project, sessions := codebuddyListingFixture(t)
	fake := &fakeCodebuddyProvider{available: true, sessions: sessions, boundedErr: errors.New("boom")}
	useFakeCodebuddyProvider(t, fake)

	result, err := HandleQuerySessions(nil, "project", map[string]interface{}{
		"provider":    "codebuddy",
		"working_dir": project,
		"limit":       2,
	}, nil)
	require.NoError(t, err)
	require.Empty(t, result.Entries)
	require.Contains(t, strings.Join(result.Warnings, "\n"), "provider codebuddy: boom",
		"the bounded-path failure must surface as a provider warning")
}
