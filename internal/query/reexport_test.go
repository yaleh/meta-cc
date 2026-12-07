package query

import (
	"go/ast"
	goparser "go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The architecture-analysis routine filed internal/query as a god package
// (12 non-test files, 38 functions, seven builder families). The families now
// live in subpackages and this package is only a re-export facade. These
// limits are the AC that finding was filed against; pinning them here means
// the package cannot grow back into a builder package between
// architecture-analysis rounds.
const (
	maxQueryFiles   = 6
	maxQueryExports = 15
)

func TestInternalQueryStaysThin(t *testing.T) {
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
		if entry.IsDir() || !strings.HasSuffix(name, ".go") {
			continue
		}
		goFiles = append(goFiles, name)
		if strings.HasSuffix(name, "_test.go") {
			continue
		}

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

	if len(goFiles) > maxQueryFiles {
		t.Errorf("internal/query has %d .go files (%v), want <= %d: move builder families into subpackages",
			len(goFiles), goFiles, maxQueryFiles)
	}
	if len(exports) > maxQueryExports {
		t.Errorf("internal/query exports %d symbols (%v), want <= %d: keep only the re-export facade",
			len(exports), exports, maxQueryExports)
	}
}
