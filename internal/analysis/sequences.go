package analysis

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/yaleh/meta-cc/internal/analyzer"
	"github.com/yaleh/meta-cc/internal/mcp/params"
)

// resolveFilePaths converts any relative paths in the slice to absolute paths
// using projectRoot as the base directory. Paths that are already absolute are
// returned unchanged. If projectRoot is empty, the slice is returned as-is.
func resolveFilePaths(files []string, projectRoot string) []string {
	if projectRoot == "" {
		return files
	}
	resolved := make([]string, len(files))
	for i, f := range files {
		if filepath.IsAbs(f) {
			resolved[i] = f
		} else {
			resolved[i] = filepath.Join(projectRoot, f)
		}
	}
	return resolved
}

// gitProjectRoot attempts to discover the git repository root via
// "git rev-parse --show-toplevel". Returns an empty string on any error so
// that callers can degrade gracefully.
func gitProjectRoot() string {
	out, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// QueryEditSequences implements the query_edit_sequences MCP tool.
func (s *Service) QueryEditSequences(args map[string]interface{}) (string, error) {
	// Extract files before loadData so we can build an empty result on no-session errors.
	var files []string
	if raw, ok := args["files"]; ok {
		switch v := raw.(type) {
		case []interface{}:
			for _, item := range v {
				if str, ok := item.(string); ok {
					files = append(files, str)
				}
			}
		case []string:
			files = v
		}
	}

	// Auto-resolve relative paths to absolute using the git project root.
	// Degrades gracefully: if git is unavailable, paths are used as-is.
	if len(files) > 0 {
		files = resolveFilePaths(files, gitProjectRoot())
	}

	includeContent := params.GetBoolParam(args, "include_content", false)
	limitPerFile := params.GetIntParam(args, "limit_per_file", 0)

	entries, _, warnings, err := s.loader.Load(args)
	if err != nil {
		// When no session files are found, return an empty result immediately
		// rather than propagating the error. This prevents hangs in git worktrees,
		// CI environments, and new clones that have no Claude session data.
		if strings.Contains(err.Error(), "failed to locate project sessions") {
			result := analyzer.BuildEditSequences(nil, files, includeContent, limitPerFile)
			return marshalResult(result)
		}
		return "", fmt.Errorf("failed to load session data: %w", err)
	}

	result := analyzer.BuildEditSequences(entries, files, includeContent, limitPerFile)
	result.Warnings = warnings
	return marshalResult(result)
}

// QueryToolSequences implements the query_tool_sequences MCP tool.
// It is backed by the single analyzer/session sequence engine
// (analyzer.DetectToolSequencesQuery); the former duplicate under
// internal/query/sequences was deleted.
func (s *Service) QueryToolSequences(args map[string]interface{}) (string, error) {
	opts := analyzer.ToolSequenceOptions{
		MinLength:      params.GetIntParam(args, "min_length", 2),
		MinOccurrences: params.GetIntParam(args, "min_occurrences", 2),
		Pattern:        params.GetStringParam(args, "pattern", ""),
		IncludeBuiltin: true,
	}
	// include_builtin defaults to true, so only an explicit boolean flips it.
	if v, ok := args["include_builtin"].(bool); ok {
		opts.IncludeBuiltin = v
	}

	entries, _, warnings, err := s.loader.Load(args)
	if err != nil {
		return "", fmt.Errorf("failed to load session data: %w", err)
	}

	result, err := analyzer.DetectToolSequencesQuery(entries, opts)
	if err != nil {
		return "", err
	}
	result.Warnings = warnings
	return marshalResult(result)
}
