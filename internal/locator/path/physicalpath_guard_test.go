package path

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// findEvalSymlinksOffenders walks internalRoot and returns the paths (relative
// to internalRoot) of non-test product .go files that call
// filepath.EvalSymlinks.
//
// Test files (_test.go) and the test-support package internal/testutil are not
// product code, so they are skipped; internal/locator is skipped too because it
// owns the one physical-path implementation (PhysicalPath / PathToHash) that
// everyone else must delegate to.
func findEvalSymlinksOffenders(internalRoot string) ([]string, error) {
	var offenders []string
	err := filepath.WalkDir(internalRoot, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(internalRoot, path)
		if err != nil {
			return err
		}
		if d.IsDir() {
			if rel == "locator" || rel == "testutil" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "EvalSymlinks" {
				return true
			}
			if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "filepath" {
				offenders = append(offenders, rel)
			}
			return true
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return offenders, nil
}

// repoInternalRoot resolves the repository's internal/ directory from this
// test file's own source location (internal/locator/path), so the guard works
// in any worktree.
func repoInternalRoot(t *testing.T) string {
	t.Helper()
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed to locate the test source file")
	}
	internalRoot := filepath.Join(filepath.Dir(thisFile), "..", "..", "..", "internal")
	if fi, err := os.Stat(internalRoot); err != nil || !fi.IsDir() {
		t.Fatalf("cannot locate the repository internal root at %s: %v", internalRoot, err)
	}
	return internalRoot
}

// TestEvalSymlinksOnlyInLocator is the mechanical guard for the physical-path
// policy consolidated in PhysicalPath: filepath.EvalSymlinks must not be
// re-encoded outside internal/locator in non-test product code, or the
// Abs+EvalSymlinks+fallback policy drifts apart again (the duplication this
// task removed). Callers that need the physical form use locator.PhysicalPath.
func TestEvalSymlinksOnlyInLocator(t *testing.T) {
	offenders, err := findEvalSymlinksOffenders(repoInternalRoot(t))
	if err != nil {
		t.Fatalf("scan internal product code: %v", err)
	}
	if len(offenders) > 0 {
		t.Errorf("filepath.EvalSymlinks must live only in internal/locator (use locator/path.PhysicalPath); found in non-test product code: %v", offenders)
	}
}

// TestFindEvalSymlinksOffenders_PositiveControl proves the guard is not
// vacuous: a product file calling filepath.EvalSymlinks is reported, while
// _test.go files, internal/locator, and internal/testutil are exempt.
func TestFindEvalSymlinksOffenders_PositiveControl(t *testing.T) {
	product := `package product

import "path/filepath"

func resolve(p string) string {
	r, err := filepath.EvalSymlinks(p)
	if err != nil {
		return p
	}
	return r
}
`
	root := t.TempDir()
	for _, rel := range []string{
		"product.go",
		"locator/physicalpath.go",
		"testutil/helper.go",
		"product_test.go",
	} {
		target := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", filepath.Dir(target), err)
		}
		if err := os.WriteFile(target, []byte(product), 0o644); err != nil {
			t.Fatalf("write %s: %v", target, err)
		}
	}

	offenders, err := findEvalSymlinksOffenders(root)
	if err != nil {
		t.Fatalf("scan fixture: %v", err)
	}
	if len(offenders) != 1 || offenders[0] != "product.go" {
		t.Fatalf("findEvalSymlinksOffenders = %v, want [product.go]", offenders)
	}
}
