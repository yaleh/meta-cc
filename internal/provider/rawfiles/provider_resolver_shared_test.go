package rawfiles

import (
	"os"
	"strings"
	"testing"
)

// TestProviderNameResolutionIsShared is the regression ratchet for finding
// dup-provider-dispatch-and-validation: ParseProviderFilter used to carry its
// own claude/codex/all switch and its own copy of the invalid-provider error
// text, duplicating the Stage 1 provider dispatcher. It now delegates to
// provider/selection; this test fails if the switch is re-inlined.
func TestProviderNameResolutionIsShared(t *testing.T) {
	src, err := os.ReadFile("rawfiles.go")
	if err != nil {
		t.Fatalf("read rawfiles.go: %v", err)
	}
	text := string(src)
	if strings.Contains(text, "switch providerName") {
		t.Error("rawfiles.go re-inlined the provider-name switch; delegate to provider/selection.Resolve instead")
	}
	if !strings.Contains(text, "selection.Resolve") {
		t.Error("rawfiles.go does not route ParseProviderFilter through the shared provider/selection resolver")
	}
}
