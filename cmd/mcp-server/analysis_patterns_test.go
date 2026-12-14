package main

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/yaleh/meta-cc/internal/analysis"
)

func TestGetWorkPatternsToolRegistered(t *testing.T) {
	tools := getToolDefinitions()
	for _, tool := range tools {
		if tool.Name == "get_work_patterns" {
			return
		}
	}
	t.Fatal("get_work_patterns not found in tool definitions")
}

func TestGetWorkPatternsToolExecution(t *testing.T) {
	result := runAnalysisTool(t, nil, func(args map[string]interface{}) (string, error) {
		return analysis.New().GetWorkPatterns(args)
	})

	_, hasToolFrequency := result["tool_frequency"]
	assert.True(t, hasToolFrequency, "result should have tool_frequency field")

	_, hasHourlyActivity := result["hourly_activity"]
	assert.True(t, hasHourlyActivity, "result should have hourly_activity field")
}
