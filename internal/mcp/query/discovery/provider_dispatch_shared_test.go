package discovery

import (
	"os"
	"strings"
	"testing"
)

// TestProviderDispatchIsShared is the regression ratchet for finding
// arch-dup-discovery-provider-dispatch: get_session_directory and
// get_session_metadata each used to carry their own provider switch and their
// own all-provider fan-out loop, so every provider-dispatch change landed
// twice. Both now route through discovery/providerdispatch; this test fails if
// either copy is re-inlined.
func TestProviderDispatchIsShared(t *testing.T) {
	for _, name := range []string{"discovery.go", "metadata/metadata.go"} {
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		text := string(src)
		if strings.Contains(text, "switch providerName") {
			t.Errorf("%s re-inlined the provider switch; route through providerdispatch.Dispatch instead", name)
		}
		if !strings.Contains(text, "providerdispatch.Dispatch") {
			t.Errorf("%s does not route through the shared providerdispatch.Dispatch", name)
		}
	}
}
