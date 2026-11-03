package analysis

import (
	"fmt"
	"log/slog"

	"github.com/yaleh/meta-cc/internal/analyzer"
	"github.com/yaleh/meta-cc/internal/mcp/params"
)

// GetTechDebt implements the get_tech_debt MCP tool.
// When stats_only is set, short-circuits to an aggregate-only summary
// (analyzer.TechDebtResultStats): marker counts (bounded to the four known
// marker labels) plus a hotspot *file count* in place of the full
// HotspotFiles path list, which can grow to one entry per matched file
// across an entire scanned source tree. Applied after any source_dir merge
// so stats_only reflects the same combined result the full response would
// (DIR-042).
func (s *Service) GetTechDebt(args map[string]interface{}) (string, error) {
	entries, toolCalls, warnings, err := s.loader.Load(args)
	if err != nil {
		return "", fmt.Errorf("failed to load session data: %w", err)
	}
	entries, toolCalls, err = applyTimeWindow(entries, toolCalls, args)
	if err != nil {
		return "", err
	}

	result, err := s.analyzers.TechDebt.GetTechDebt(entries, toolCalls)
	if err != nil {
		return "", fmt.Errorf("get tech debt failed: %w", err)
	}

	sourceDir := params.GetStringParam(args, "source_dir", "")
	var scanWarning string
	if sourceDir != "" {
		if srcResult, scanErr := s.analyzers.TechDebt.ScanSourceDir(sourceDir); scanErr == nil {
			result = analyzer.MergeTechDebtResults(result, srcResult, analyzer.DataSourceMeasured)
		} else {
			slog.Warn("ScanSourceDir failed, returning session-only result", "source_dir", sourceDir, "error", scanErr)
			scanWarning = fmt.Sprintf("source_dir scan failed for %s: %v", sourceDir, scanErr)
		}
	}

	// Set before the stats_only conversion so TechDebtResultStats carries the
	// warnings through to the aggregate response (DIR-018).
	result.Warnings = warnings
	if scanWarning != "" {
		result.Warnings = append(result.Warnings, scanWarning)
	}

	if params.GetBoolParam(args, "stats_only", false) {
		return marshalResult(analyzer.TechDebtResultStats(result))
	}

	return marshalResult(result)
}
