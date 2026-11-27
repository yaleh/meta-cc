package techdebt

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"

	"github.com/yaleh/meta-cc/internal/analyzer/provenance"
	"github.com/yaleh/meta-cc/internal/types"
)

// GetTechDebt scans toolCalls for debt markers (the four labels matched by
// markerPattern) in outputs and detects unresolved errors (tool calls with
// status "error" that have no subsequent success call with the same tool
// name). Hotspot entries carry provenance "session".
func GetTechDebt(entries []types.SessionEntry, toolCalls []types.ToolCall) (*TechDebtResult, error) {
	labelCounts := make(map[string]int)
	fileDebt := make(map[string]FileDebt)

	for _, tc := range toolCalls {
		if !scannerToolNames[tc.ToolName] {
			continue
		}
		matches := markerPattern.FindAllString(tc.Output, -1)
		if len(matches) == 0 {
			continue
		}
		for _, m := range matches {
			labelCounts[m]++
		}
		if fp := getFilePath(tc.Input); fp != "" {
			fd := fileDebt[fp]
			fd.File = fp
			fd.MarkerCount += len(matches)
			fd.Provenance = ProvenanceSession
			fileDebt[fp] = fd
		}
	}

	// Detect open issues: error calls with no subsequent success for same tool
	openIssues := 0
	for i, tc := range toolCalls {
		if tc.Status != "error" {
			continue
		}
		fixed := false
		for j := i + 1; j < len(toolCalls); j++ {
			if toolCalls[j].ToolName == tc.ToolName && toolCalls[j].Status == "success" {
				fixed = true
				break
			}
		}
		if !fixed {
			openIssues++
		}
	}

	// OpenIssues is heuristic (ADR-007): the session scan always applies it, so
	// its field provenance is "estimated" regardless of the resulting count.
	return buildTechDebtResult(labelCounts, fileDebt, openIssues, provenance.DataSourceMeasured, []string{"open_issues"}), nil
}

// ScanSourceDir walks sourceDir recursively, scanning known code files for
// debt markers in comment context (see markerScanner). Hidden directories
// (.git, node_modules, etc.) are skipped; documentation and data files
// (.md, .json) are not scanned. Scanning stops after maxFiles (safety cap).
// The returned result keeps dominant provenance.DataSourceMeasured provenance but lists
// "markers" and "hotspot_files" as estimated (ADR-007): markerScanner is a
// language-aware lexical heuristic, not a parser, so its comment-context
// classification can under-count unsupported syntax. Hotspot entries carry
// provenance "source".
func ScanSourceDir(sourceDir string) (*TechDebtResult, error) {
	labelCounts := make(map[string]int)
	fileDebt := make(map[string]FileDebt)
	filesScanned := 0
	const maxFiles = 10000

	err := filepath.Walk(sourceDir, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // skip unreadable entries
		}
		if info.IsDir() {
			base := info.Name()
			if hiddenDirNames[base] {
				return filepath.SkipDir
			}
			return nil
		}
		ext := strings.ToLower(filepath.Ext(p))
		if !knownCodeExtensions[ext] {
			return nil
		}
		filesScanned++
		if filesScanned > maxFiles {
			return nil // silently stop scanning
		}

		f, err := os.Open(p)
		if err != nil {
			return nil
		}

		// NOTE(DIR-038): this hand-rolled bufio.NewReader + ReadBytes('\n')
		// loop predates and duplicates the shape now crystallized in
		// parser.ReadLineBounded (internal/parser/bounded_reader.go).
		// Migrating it is tracked as optional/best-effort follow-up, not
		// done here, to keep this task's diff scoped to closing the
		// check-no-scanner violation in
		// internal/provider/codex/appserver/client.go.
		scanner := newMarkerScanner(ext)
		reader := bufio.NewReader(f)
		lineCount := 0
		fileTotal := 0
		for {
			line, readErr := reader.ReadBytes('\n')
			if len(line) > 0 {
				lineCount++
				// Cap lines per file to avoid pathological files
				if lineCount > 20000 {
					break
				}
				if matches := scanner.countLine(line); len(matches) > 0 {
					for _, m := range matches {
						labelCounts[m]++
					}
					fileTotal += len(matches)
				}
			}
			if readErr != nil {
				break
			}
		}
		f.Close()
		if fileTotal > 0 {
			fileDebt[p] = FileDebt{File: p, MarkerCount: fileTotal, Provenance: ProvenanceSource}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return buildTechDebtResult(labelCounts, fileDebt, 0, provenance.DataSourceMeasured, []string{"markers", "hotspot_files"}), nil
}

// getFilePath extracts file path from tool input map.
func getFilePath(input map[string]interface{}) string {
	for _, key := range []string{"file_path", "path"} {
		if v, ok := input[key]; ok {
			if s, ok := v.(string); ok && s != "" {
				return s
			}
		}
	}
	return ""
}
