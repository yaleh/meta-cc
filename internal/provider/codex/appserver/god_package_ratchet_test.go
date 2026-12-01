package appserver

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// godPackageStructThreshold mirrors archguard's `tooManyStructs` cut-off for
// Go packages: at this many struct type declarations in a package's
// non-test files, `archguard query --god-packages` flags the package.
const godPackageStructThreshold = 20

// wireProtocolDTOs are the types the god-package finding
// (god-package-codex-appserver, 2026-12-01) identified as belonging to the
// wire-protocol subpackage rather than to appserver itself.
var wireProtocolDTOs = []string{
	"Envelope", "RPCError", "ClientInfo",
	"InitializeParams", "InitializeResult",
	"ThreadListParams", "ThreadListResult",
	"ThreadReadParams", "ThreadReadResult",
	"Thread", "Turn", "ThreadItem",
}

// TestAppserverStructBudgetIsBelowGodPackageThreshold is the mechanical
// ratchet for the god-package split that moved the wire DTOs into
// appserver/protocol. It applies the same rule archguard applies — struct
// type declarations in non-test .go files — so the package cannot silently
// creep back to the detector's cut-off as code is added.
func TestAppserverStructBudgetIsBelowGodPackageThreshold(t *testing.T) {
	names, err := structTypeNames(".")
	if err != nil {
		t.Fatalf("scan package structs: %v", err)
	}
	t.Logf("appserver non-test struct declarations = %d (archguard tooManyStructs threshold = %d, was 20 before the split)",
		len(names), godPackageStructThreshold)
	if len(names) >= godPackageStructThreshold {
		t.Fatalf("appserver declares %d structs, at/above archguard's tooManyStructs threshold %d: %v",
			len(names), godPackageStructThreshold, names)
	}
}

// TestWireProtocolDTOsLiveInProtocolPackage pins the other half of the
// split: each DTO must be a real struct declaration in appserver/protocol,
// not a re-declared struct in the parent package.
func TestWireProtocolDTOsLiveInProtocolPackage(t *testing.T) {
	names, err := structTypeNames(filepath.Join(".", "protocol"))
	if err != nil {
		t.Fatalf("scan protocol package structs: %v", err)
	}
	for _, want := range wireProtocolDTOs {
		if !names[want] {
			t.Errorf("wire DTO %s is not declared as a struct in appserver/protocol", want)
		}
	}
}

// structTypeNames parses every non-test .go file in dir and returns the set
// of type names declared with a struct type (the exact shape archguard's
// Go struct builder counts).
func structTypeNames(dir string) (map[string]bool, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	fset := token.NewFileSet()
	names := make(map[string]bool)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") ||
			strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return nil, err
		}
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				continue
			}
			for _, spec := range gen.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				if _, ok := typeSpec.Type.(*ast.StructType); ok {
					names[typeSpec.Name.Name] = true
				}
			}
		}
	}
	return names, nil
}
