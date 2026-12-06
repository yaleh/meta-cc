package metrics

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"testing"
)

// TestResourceGettersRespectSentinelContract is a smoke test for the exported
// resource getters: they report a real reading, or the -1 sentinel on failure,
// and never panic.
func TestResourceGettersRespectSentinelContract(t *testing.T) {
	if got := GetCPUUtilization(); got < -1 {
		t.Fatalf("GetCPUUtilization() = %v, want >= -1", got)
	}
	if got := GetFileDescriptorCount(); got < -1 {
		t.Fatalf("GetFileDescriptorCount() = %v, want >= -1", got)
	}
}

// TestProcessLookupHasSingleCallSite guards the de-duplication the task exists
// to perform: the process-handle lookup prologue must be built in exactly one
// place, and both resource getters must delegate to that shared helper.
func TestProcessLookupHasSingleCallSite(t *testing.T) {
	src, err := os.ReadFile("metrics.go")
	if err != nil {
		t.Fatalf("read metrics.go: %v", err)
	}

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "metrics.go", src, 0)
	if err != nil {
		t.Fatalf("parse metrics.go: %v", err)
	}

	newProcessCalls := 0
	delegates := map[string]bool{}

	ast.Inspect(file, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncDecl:
			switch x.Name.Name {
			case "GetCPUUtilization", "GetFileDescriptorCount":
				ast.Inspect(x.Body, func(m ast.Node) bool {
					call, ok := m.(*ast.CallExpr)
					if !ok {
						return true
					}
					if ident, ok := call.Fun.(*ast.Ident); ok && ident.Name == "withProcess" {
						delegates[x.Name.Name] = true
					}
					return true
				})
			}
		case *ast.SelectorExpr:
			if ident, ok := x.X.(*ast.Ident); ok && ident.Name == "process" && x.Sel.Name == "NewProcess" {
				newProcessCalls++
			}
		}
		return true
	})

	if newProcessCalls != 1 {
		t.Fatalf("process.NewProcess call sites in metrics.go = %d, want 1", newProcessCalls)
	}
	for _, name := range []string{"GetCPUUtilization", "GetFileDescriptorCount"} {
		if !delegates[name] {
			t.Errorf("%s does not delegate to withProcess", name)
		}
	}
}
