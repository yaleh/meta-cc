package filter

import (
	"fmt"
	"strings"

	"github.com/yaleh/meta-cc/internal/types"
)

// Valid filter fields for different data types
var validFields = map[string][]string{
	"tool_calls": {"status", "tool", "uuid"},
	"entries":    {"type", "uuid", "role"},
}

// Condition represents a filter condition
type Condition struct {
	Field string // Field name (e.g., "status", "tool", "type")
	Value string // Value
}

// Filter represents a set of filter conditions
type Filter struct {
	Conditions []Condition
}

// ParseFilter parses a filter string (format: key=value,key2=value2)
func ParseFilter(filterStr string) (*Filter, error) {
	if filterStr == "" {
		return &Filter{}, nil
	}

	filter := &Filter{}
	parts := strings.Split(filterStr, ",")

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		kv := strings.SplitN(part, "=", 2)
		if len(kv) != 2 {
			return nil, fmt.Errorf("invalid filter format: %s (expected key=value)", part)
		}

		filter.Conditions = append(filter.Conditions, Condition{
			Field: strings.TrimSpace(kv[0]),
			Value: strings.TrimSpace(kv[1]),
		})
	}

	return filter, nil
}

// ApplyFilter applies filter to data
// Supports []types.ToolCall and []types.SessionEntry
func ApplyFilter(data interface{}, filter *Filter) interface{} {
	if filter == nil || len(filter.Conditions) == 0 {
		return data
	}

	switch v := data.(type) {
	case []types.ToolCall:
		return filterToolCalls(v, filter)
	case []types.SessionEntry:
		return filterSessionEntries(v, filter)
	default:
		// Unsupported type, return original data
		return data
	}
}

// filterSlice is the single range/append filtering loop shared by every
// ApplyFilter dispatch branch. Keeping one loop body here means the filtering
// semantics (order preserved, non-matching elements dropped, nil on no match)
// cannot drift between element types; callers supply only the predicate.
func filterSlice[T any](items []T, keep func(T) bool) []T {
	var result []T

	for _, item := range items {
		if keep(item) {
			result = append(result, item)
		}
	}

	return result
}

func filterToolCalls(toolCalls []types.ToolCall, filter *Filter) []types.ToolCall {
	return filterSlice(toolCalls, func(tc types.ToolCall) bool {
		return matchesToolCall(tc, filter)
	})
}

func matchesToolCall(tc types.ToolCall, filter *Filter) bool {
	for _, cond := range filter.Conditions {
		switch cond.Field {
		case "status":
			if tc.Status != cond.Value {
				return false
			}
		case "tool":
			if tc.ToolName != cond.Value {
				return false
			}
		case "uuid":
			if tc.UUID != cond.Value {
				return false
			}
		}
	}

	return true
}

func filterSessionEntries(entries []types.SessionEntry, filter *Filter) []types.SessionEntry {
	return filterSlice(entries, func(entry types.SessionEntry) bool {
		return matchesSessionEntry(entry, filter)
	})
}

func matchesSessionEntry(entry types.SessionEntry, filter *Filter) bool {
	for _, cond := range filter.Conditions {
		switch cond.Field {
		case "type":
			if entry.Type != cond.Value {
				return false
			}
		case "uuid":
			if entry.UUID != cond.Value {
				return false
			}
		case "role":
			if entry.Message == nil || entry.Message.Role != cond.Value {
				return false
			}
		}
	}

	return true
}

// ValidateFilterField checks if a field name is valid for the data type
func ValidateFilterField(field string, dataType string) error {
	allowed, ok := validFields[dataType]
	if !ok {
		return fmt.Errorf("unknown data type: %s", dataType)
	}

	for _, valid := range allowed {
		if field == valid {
			return nil
		}
	}

	return fmt.Errorf("invalid field '%s' for %s (valid fields: %v)", field, dataType, allowed)
}

// ParseWhereCondition is an alias for ParseFilter with more SQL-like naming
// Syntax: "field=value,field2=value2" (comma-separated AND conditions)
func ParseWhereCondition(where string) (*Filter, error) {
	return ParseFilter(where)
}

// ApplyWhere applies a WHERE-style filter with field validation
func ApplyWhere(data interface{}, where string, dataType string) (interface{}, error) {
	filter, err := ParseWhereCondition(where)
	if err != nil {
		return nil, err
	}

	// Validate filter fields
	for _, cond := range filter.Conditions {
		if err := ValidateFilterField(cond.Field, dataType); err != nil {
			// Return error for invalid fields
			return nil, err
		}
	}

	return ApplyFilter(data, filter), nil
}
