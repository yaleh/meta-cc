package discovery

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

// Structural ratchets for the discovery god-file split
// (finding arch-god-file-query-discovery). discovery.go used to be this
// package's only file — 632 lines and 17 functions mixing provider dispatch,
// per-provider directory and metadata shaping, JSONL schema/template data and
// filesystem helpers. Those responsibilities now live in focused sibling
// packages: discovery/{metadata,paths,providerdispatch,schema,templates}.
//
// These tests turn the finding's acceptance reading — "no file exceeds 300
// non-comment lines" — into a mechanical ratchet instead of a one-off
// measurement, so a later edit cannot silently regrow a god file in this tree.
//
// Both budgets are deliberately loose relative to the post-split sizes so the
// discovery families can keep growing; they only reject a return to a
// god-file-shaped file or function.
const (
	discoveryFileCodeLineBudget = 300
	discoveryMaxFunctionLines   = 100
)

// TestDiscoveryTreeFileBudget pins every .go file in this package tree
// (including its sibling packages) to at most discoveryFileCodeLineBudget code
// lines. A code line is a line that still has non-whitespace content after all
// comments are blanked out, so neither blank lines nor comment-only lines count
// while a line ending in a trailing comment still does.
func TestDiscoveryTreeFileBudget(t *testing.T) {
	checked := 0
	err := filepath.Walk(".", func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if info.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		checked++
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		codeLines, err := countCodeLines(src)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		if codeLines > discoveryFileCodeLineBudget {
			t.Errorf("%s has %d code lines, over the %d-line god-file budget; move the added responsibility into its own sibling package", path, codeLines, discoveryFileCodeLineBudget)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk package tree: %v", err)
	}
	if checked == 0 {
		t.Fatal("checked no .go files; the file-budget guard would be vacuous")
	}
}

// TestDiscoveryTreeFunctionBudget pins every production function/method in the
// tree to at most discoveryMaxFunctionLines lines.
func TestDiscoveryTreeFunctionBudget(t *testing.T) {
	fset := token.NewFileSet()
	checked := 0
	err := filepath.Walk(".", func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			fn, ok := n.(*ast.FuncDecl)
			if !ok {
				return true
			}
			checked++
			length := fset.Position(fn.End()).Line - fset.Position(fn.Pos()).Line + 1
			if length > discoveryMaxFunctionLines {
				t.Errorf("%s: %s is %d lines, over the %d-line function budget", path, fn.Name.Name, length, discoveryMaxFunctionLines)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatalf("walk package tree: %v", err)
	}
	if checked == 0 {
		t.Fatal("parsed no functions; the function-budget guard would be vacuous")
	}
}

// TestCountCodeLinesPositiveControl keeps the file-budget guard honest: if
// countCodeLines ever collapsed to zero it would make every file look compliant.
func TestCountCodeLinesPositiveControl(t *testing.T) {
	src := []byte("package p\n\n// comment only\nfunc f() {\n\tx := 1 // trailing\n\t_ = x\n}\n/* block\ncomment */\n")
	got, err := countCodeLines(src)
	if err != nil {
		t.Fatalf("countCodeLines: %v", err)
	}
	const want = 5 // package, func, x := 1, _ = x, }
	if got != want {
		t.Fatalf("countCodeLines = %d, want %d", got, want)
	}
}

// countCodeLines returns the number of lines that contain code: blank lines and
// lines wholly covered by comments do not count. Comments are blanked in place
// (newlines kept) so a trailing comment does not hide the code before it.
func countCodeLines(src []byte) (int, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "memory.go", src, parser.ParseComments)
	if err != nil {
		return 0, err
	}
	masked := append([]byte(nil), src...)
	for _, group := range file.Comments {
		for _, c := range group.List {
			for i := c.Pos() - 1; i < c.End()-1 && int(i) < len(masked); i++ {
				if masked[i] != '\n' {
					masked[i] = ' '
				}
			}
		}
	}
	code := 0
	for _, line := range bytes.Split(masked, []byte("\n")) {
		if len(bytes.TrimSpace(line)) > 0 {
			code++
		}
	}
	return code, nil
}
