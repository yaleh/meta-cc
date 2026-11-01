package analysis

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Structural ratchets for the architecture-analysis god-object split
// (finding god-object-analysis-service). They make the task's acceptance
// readings mechanical instead of one-off measurements:
//
//   - service.go, the facade, stays at or below 300 lines;
//   - no function or method in the package's production files exceeds 100
//     lines.
//
// Both budgets are deliberately loose relative to the post-split sizes so the
// analysis families can keep growing — the ratchet only rejects a return to a
// 992-line god file or a 200-line handler.
const (
	serviceFileLineBudget = 300
	maxFunctionLines      = 100
)

// TestServiceFileStaysUnderLineBudget pins service.go's size budget.
func TestServiceFileStaysUnderLineBudget(t *testing.T) {
	data, err := os.ReadFile("service.go")
	if err != nil {
		t.Fatalf("read service.go: %v", err)
	}
	lines := bytes.Count(data, []byte("\n"))
	if len(data) > 0 && data[len(data)-1] != '\n' {
		lines++
	}
	if lines > serviceFileLineBudget {
		t.Fatalf("service.go is %d lines, over the %d-line god-object budget; move the added code into its analysis-family file", lines, serviceFileLineBudget)
	}
}

// TestNoFunctionExceedsLineBudget pins every production function/method in
// internal/analysis to maxFunctionLines lines or fewer.
func TestNoFunctionExceedsLineBudget(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("glob package files: %v", err)
	}
	fset := token.NewFileSet()
	checked := 0
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			fn, ok := n.(*ast.FuncDecl)
			if !ok {
				return true
			}
			checked++
			start := fset.Position(fn.Pos()).Line
			end := fset.Position(fn.End()).Line
			if length := end - start + 1; length > maxFunctionLines {
				t.Errorf("%s: %s is %d lines, over the %d-line function budget", name, fn.Name.Name, length, maxFunctionLines)
			}
			return true
		})
	}
	if checked == 0 {
		t.Fatal("parsed no functions; the line-budget guard would be vacuous")
	}
}
