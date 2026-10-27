package executor

import (
	"context"

	"github.com/yaleh/meta-cc/internal/mcp/executor/analysistools"
)

// edit_sequences_handler.go keeps the query_edit_sequences registration; the
// implementation lives in analysistools.

func init() {
	registerHandler("query_edit_sequences", func(ctx context.Context, e *ToolExecutor, params map[string]interface{}) (string, error) {
		return analysistools.HandleQueryEditSequences(ctx, e, params)
	})
}
