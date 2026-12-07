package resources

import (
	"fmt"

	"github.com/yaleh/meta-cc/internal/filter"
	"github.com/yaleh/meta-cc/internal/types"
)

// FilterToolCalls returns the tool calls whose filter expression evaluates to
// true. Each call is exposed to the expression as the record fields tool,
// status, uuid, and error. An empty expression returns the input unchanged.
func FilterToolCalls(toolCalls []types.ToolCall, expression string) ([]types.ToolCall, error) {
	if expression == "" {
		return toolCalls, nil
	}

	expr, err := filter.ParseExpression(expression)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrFilterInvalid, err)
	}

	var filtered []types.ToolCall
	for _, tc := range toolCalls {
		record := map[string]interface{}{
			"tool":   tc.ToolName,
			"status": tc.Status,
			"uuid":   tc.UUID,
			"error":  tc.Error,
		}

		match, evalErr := expr.Evaluate(record)
		if evalErr != nil {
			return nil, fmt.Errorf("%w: %v", ErrFilterInvalid, evalErr)
		}

		if match {
			filtered = append(filtered, tc)
		}
	}

	return filtered, nil
}
