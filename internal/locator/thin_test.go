package locator

import (
	"go/ast"
	goparser "go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The architecture-analysis routine filed internal/locator as a god package
// (11 non-test files, 7 structs, 27 functions, 15 distinct internal importers):
// it mixed the agy, codex and Claude session-store layouts with generic path
// and subagent-transcript utilities. Those concerns now live in subpackages
// (agy, codex, session, transcript, sessionfile, path); this package keeps only
// the shared working-directory primitive and the two thin scope/locate
// helpers. These limits pin that split so the root cannot grow back into a
// locator implementation between architecture-analysis rounds. The per-package
// fan-in bound (no locator package over 8 importers) is the finding's own AC.
const (
	maxLocatorFiles   = 3
	maxLocatorExports = 4
)

func TestInternalLocatorStaysThin(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read package dir: %v", err)
	}

	var (
		goFiles []string
		exports []string
		fset    = token.NewFileSet()
	)

	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		goFiles = append(goFiles, name)

		file, err := goparser.ParseFile(fset, filepath.Join(".", name), nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil && d.Name.IsExported() {
					exports = append(exports, d.Name.Name)
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						if s.Name.IsExported() {
							exports = append(exports, s.Name.Name)
						}
					case *ast.ValueSpec:
						for _, ident := range s.Names {
							if ident.IsExported() {
								exports = append(exports, ident.Name)
							}
						}
					}
				}
			}
		}
	}

	if len(goFiles) > maxLocatorFiles {
		t.Errorf("internal/locator has %d non-test .go files (%v), want <= %d: move locator families into subpackages",
			len(goFiles), goFiles, maxLocatorFiles)
	}
	if len(exports) > maxLocatorExports {
		t.Errorf("internal/locator exports %d symbols (%v), want <= %d: keep only the shared path primitive + scope/locate helpers",
			len(exports), exports, maxLocatorExports)
	}
}
