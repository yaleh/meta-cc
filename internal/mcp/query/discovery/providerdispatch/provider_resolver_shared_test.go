package providerdispatch

import (
	"os"
	"strings"
	"testing"
)

// TestProviderNameResolutionIsShared is the regression ratchet for finding
// dup-provider-dispatch-and-validation: Dispatch used to own its own copy of
// the canonical invalid-provider error text, which then had to stay in sync
// with provider/rawfiles. It now delegates to provider/selection; this test
// fails if the error text is re-inlined here.
func TestProviderNameResolutionIsShared(t *testing.T) {
	src, err := os.ReadFile("providerdispatch.go")
	if err != nil {
		t.Fatalf("read providerdispatch.go: %v", err)
	}
	text := string(src)
	if strings.Contains(text, `"invalid provider`) {
		t.Error("providerdispatch.go re-inlined the canonical invalid-provider error; use provider/selection.InvalidError")
	}
	if !strings.Contains(text, "selection.") {
		t.Error("providerdispatch.go does not route provider-name resolution through the shared provider/selection resolver")
	}
}
