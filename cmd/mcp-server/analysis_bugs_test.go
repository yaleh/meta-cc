package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yaleh/meta-cc/internal/analysis"
)

// TestAnalyzeBugsToolRegistered verifies analyze_bugs appears in getToolDefinitions()
func TestAnalyzeBugsToolRegistered(t *testing.T) {
	tools := getToolDefinitions()
	for _, tool := range tools {
		if tool.Name == "analyze_bugs" {
			return
		}
	}
	t.Fatal("analyze_bugs not found in tool definitions")
}

// runAnalysisTool collapses the copy-pasted test.jsonl fixture prologue shared by
// the analysis tool execution tests: it resolves test.jsonl, points
// META_CC_PROJECTS_ROOT at a temporary project, injects the resulting working_dir
// into toolArgs, invokes the tool, and decodes its JSON output.
func runAnalysisTool(t *testing.T, toolArgs map[string]interface{}, invoke func(args map[string]interface{}) (string, error)) map[string]interface{} {
	t.Helper()

	testJSONL, err := filepath.Abs("test.jsonl")
	require.NoError(t, err)
	_, err = os.Stat(testJSONL)
	require.NoError(t, err, "test.jsonl must exist")

	projectPath := setupAnalysisTestProjectDir(t, testJSONL)
	if toolArgs == nil {
		toolArgs = map[string]interface{}{}
	}
	toolArgs["working_dir"] = projectPath

	output, err := invoke(toolArgs)
	require.NoError(t, err, "analysis tool execution should not return error")
	require.NotEmpty(t, output, "output should not be empty")

	var result map[string]interface{}
	require.NoError(t, json.Unmarshal([]byte(output), &result), "output should be valid JSON")
	return result
}

// TestAnalyzeBugsToolExecution loads test.jsonl and verifies valid JSON output
func TestAnalyzeBugsToolExecution(t *testing.T) {
	result := runAnalysisTool(t, nil, func(args map[string]interface{}) (string, error) {
		return analysis.New().AnalyzeBugs(args)
	})

	_, hasPatterns := result["patterns"]
	assert.True(t, hasPatterns, "result should have 'patterns' field")

	_, hasTotalPairs := result["total_pairs"]
	assert.True(t, hasTotalPairs, "result should have 'total_pairs' field")
}
