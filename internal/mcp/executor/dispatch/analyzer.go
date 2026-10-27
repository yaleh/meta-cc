package dispatch

import "github.com/yaleh/meta-cc/internal/analysis"

// NewDefaultAnalysisService builds the production analysis service.
func NewDefaultAnalysisService() analysis.AnalysisService {
	return analysis.New()
}
