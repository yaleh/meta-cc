package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestTruncateMessageContent tests message content truncation
func TestTruncateMessageContent(t *testing.T) {
	tests := []struct {
		name           string
		messages       []interface{}
		maxLen         int
		expectTruncate bool
		expectContent  string
	}{
		{
			name: "truncate long content",
			messages: []interface{}{
				map[string]interface{}{
					"turn_sequence": float64(1),
					"timestamp":     "2025-10-06T12:00:00Z",
					"content":       strings.Repeat("a", 1000),
				},
			},
			maxLen:         500,
			expectTruncate: true,
			expectContent:  strings.Repeat("a", 500) + "... [TRUNCATED]",
		},
		{
			name: "short content not truncated",
			messages: []interface{}{
				map[string]interface{}{
					"turn_sequence": float64(1),
					"timestamp":     "2025-10-06T12:00:00Z",
					"content":       "short content",
				},
			},
			maxLen:         500,
			expectTruncate: false,
			expectContent:  "short content",
		},
		{
			name: "zero maxLen returns original",
			messages: []interface{}{
				map[string]interface{}{
					"content": strings.Repeat("a", 1000),
				},
			},
			maxLen:         0,
			expectTruncate: false,
			expectContent:  strings.Repeat("a", 1000),
		},
		{
			name: "negative maxLen returns original",
			messages: []interface{}{
				map[string]interface{}{
					"content": strings.Repeat("a", 1000),
				},
			},
			maxLen:         -1,
			expectTruncate: false,
			expectContent:  strings.Repeat("a", 1000),
		},
		{
			name:           "empty messages",
			messages:       []interface{}{},
			maxLen:         500,
			expectTruncate: false,
		},
		{
			name: "message without content field",
			messages: []interface{}{
				map[string]interface{}{
					"turn_sequence": float64(1),
					"timestamp":     "2025-10-06T12:00:00Z",
				},
			},
			maxLen:         500,
			expectTruncate: false,
		},
		{
			name: "non-map message",
			messages: []interface{}{
				"string message",
			},
			maxLen:         500,
			expectTruncate: false,
		},
		{
			name: "multiple messages with mixed lengths",
			messages: []interface{}{
				map[string]interface{}{
					"turn_sequence": float64(1),
					"content":       "short",
				},
				map[string]interface{}{
					"turn_sequence": float64(2),
					"content":       strings.Repeat("b", 1000),
				},
			},
			maxLen:         500,
			expectTruncate: false, // We'll check individually
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := TruncateMessageContent(tt.messages, tt.maxLen)

			if len(result) != len(tt.messages) {
				t.Errorf("expected %d messages, got %d", len(tt.messages), len(result))
				return
			}

			// Skip detailed checks for empty or special cases
			if len(tt.messages) == 0 || tt.name == "message without content field" || tt.name == "non-map message" {
				return
			}

			// Check first message
			if len(result) > 0 {
				msgMap, ok := result[0].(map[string]interface{})
				if !ok && tt.name != "non-map message" {
					t.Error("expected first result to be a map")
					return
				}

				if ok && tt.expectContent != "" {
					content, _ := msgMap["content"].(string)
					if content != tt.expectContent {
						t.Errorf("expected content=%q, got %q", tt.expectContent, content)
					}
				}

				if ok && tt.expectTruncate {
					truncated, _ := msgMap["content_truncated"].(bool)
					if !truncated {
						t.Error("expected content_truncated=true")
					}

					origLen, _ := msgMap["original_length"].(int)
					if origLen != 1000 {
						t.Errorf("expected original_length=1000, got %d", origLen)
					}
				}

				if ok && !tt.expectTruncate && tt.name == "short content not truncated" {
					if _, exists := msgMap["content_truncated"]; exists {
						t.Error("content_truncated should not exist for non-truncated messages")
					}
				}
			}

			// Special check for multiple messages test
			if tt.name == "multiple messages with mixed lengths" {
				// First message should not be truncated
				msg1, _ := result[0].(map[string]interface{})
				if _, exists := msg1["content_truncated"]; exists {
					t.Error("first message should not be truncated")
				}

				// Second message should be truncated
				msg2, _ := result[1].(map[string]interface{})
				truncated, _ := msg2["content_truncated"].(bool)
				if !truncated {
					t.Error("second message should be truncated")
				}
			}
		})
	}
}

// TestApplyContentSummary tests content summary mode
func TestApplyContentSummary(t *testing.T) {
	tests := []struct {
		name           string
		messages       []interface{}
		expectPreview  string
		expectFields   []string
		unexpectFields []string
	}{
		{
			name: "long content creates preview",
			messages: []interface{}{
				map[string]interface{}{
					"turn_sequence": float64(42),
					"timestamp":     "2025-10-06T12:00:00Z",
					"content":       strings.Repeat("a", 200),
					"extra_field":   "should be removed",
				},
			},
			expectPreview:  strings.Repeat("a", 100) + "...",
			expectFields:   []string{"turn_sequence", "timestamp", "content_preview"},
			unexpectFields: []string{"content", "extra_field"},
		},
		{
			name: "short content no ellipsis",
			messages: []interface{}{
				map[string]interface{}{
					"turn_sequence": float64(1),
					"timestamp":     "2025-10-06T12:00:00Z",
					"content":       "short",
				},
			},
			expectPreview:  "short",
			expectFields:   []string{"turn_sequence", "timestamp", "content_preview"},
			unexpectFields: []string{"content"},
		},
		{
			name: "missing content field",
			messages: []interface{}{
				map[string]interface{}{
					"turn_sequence": float64(1),
					"timestamp":     "2025-10-06T12:00:00Z",
				},
			},
			expectPreview:  "",
			expectFields:   []string{"turn_sequence", "timestamp", "content_preview"},
			unexpectFields: []string{"content"},
		},
		{
			name:          "empty messages",
			messages:      []interface{}{},
			expectFields:  []string{},
			expectPreview: "",
		},
		{
			name: "non-map message",
			messages: []interface{}{
				"string message",
			},
			expectFields: []string{},
		},
		{
			name: "nested message.content structure",
			messages: []interface{}{
				map[string]interface{}{
					"type":      "user",
					"timestamp": "2026-03-08T07:57:25Z",
					"uuid":      "abc-123",
					"message": map[string]interface{}{
						"content": strings.Repeat("b", 200),
						"role":    "user",
					},
				},
			},
			expectPreview:  strings.Repeat("b", 100) + "...",
			expectFields:   []string{"timestamp", "content_preview", "turn_sequence", "uuid"},
			unexpectFields: []string{"message", "type"},
		},
		{
			name: "nested message.content short",
			messages: []interface{}{
				map[string]interface{}{
					"type":      "user",
					"timestamp": "2026-03-08T08:00:00Z",
					"message": map[string]interface{}{
						"content": "short nested",
						"role":    "user",
					},
				},
			},
			expectPreview:  "short nested",
			expectFields:   []string{"timestamp", "content_preview", "turn_sequence", "uuid"},
			unexpectFields: []string{"message"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ApplyContentSummary(tt.messages, 100)

			if len(result) != len(tt.messages) {
				t.Errorf("expected %d messages, got %d", len(tt.messages), len(result))
				return
			}

			if len(result) == 0 {
				return
			}

			// Check first message
			if tt.name != "non-map message" {
				msgMap, ok := result[0].(map[string]interface{})
				if !ok {
					if tt.name != "non-map message" {
						t.Error("expected first result to be a map")
					}
					return
				}

				// Check expected fields exist
				for _, field := range tt.expectFields {
					if _, exists := msgMap[field]; !exists {
						t.Errorf("expected field %q to exist", field)
					}
				}

				// Check unexpected fields don't exist
				for _, field := range tt.unexpectFields {
					if _, exists := msgMap[field]; exists {
						t.Errorf("field %q should not exist", field)
					}
				}

				// Check preview content
				if tt.expectPreview != "" {
					preview, _ := msgMap["content_preview"].(string)
					if preview != tt.expectPreview {
						t.Errorf("expected preview=%q, got %q", tt.expectPreview, preview)
					}
				}
			}
		})
	}
}

// TestApplyContentSummary_TurnSequenceAndUUID verifies turn_sequence is array index and uuid is passed through
func TestApplyContentSummary_TurnSequenceAndUUID(t *testing.T) {
	messages := []interface{}{
		map[string]interface{}{
			"type":      "user",
			"timestamp": "2026-03-08T07:00:00Z",
			"uuid":      "first-uuid",
			"message":   map[string]interface{}{"content": "msg0", "role": "user"},
		},
		map[string]interface{}{
			"type":      "user",
			"timestamp": "2026-03-08T07:01:00Z",
			"uuid":      "second-uuid",
			"message":   map[string]interface{}{"content": "msg1", "role": "user"},
		},
		map[string]interface{}{
			"type":      "user",
			"timestamp": "2026-03-08T07:02:00Z",
			"uuid":      "third-uuid",
			"message":   map[string]interface{}{"content": "msg2", "role": "user"},
		},
	}

	result := ApplyContentSummary(messages, 100)

	for i, r := range result {
		m := r.(map[string]interface{})

		// turn_sequence should be array index
		ts, ok := m["turn_sequence"].(int)
		if !ok {
			t.Errorf("result[%d]: turn_sequence should be int, got %T", i, m["turn_sequence"])
			continue
		}
		if ts != i {
			t.Errorf("result[%d]: expected turn_sequence=%d, got %d", i, i, ts)
		}

		// uuid should be passed through from original
		uuid, ok := m["uuid"].(string)
		if !ok {
			t.Errorf("result[%d]: uuid should be string", i)
			continue
		}
		expectedUUID := messages[i].(map[string]interface{})["uuid"].(string)
		if uuid != expectedUUID {
			t.Errorf("result[%d]: expected uuid=%q, got %q", i, expectedUUID, uuid)
		}

		// content_preview should match
		preview := m["content_preview"].(string)
		expectedPreview := "msg" + string(rune('0'+i))
		if preview != expectedPreview {
			t.Errorf("result[%d]: expected preview=%q, got %q", i, expectedPreview, preview)
		}
	}
}

// TestTruncateMessageContent_Immutability tests that original messages are not mutated
func TestTruncateMessageContent_Immutability(t *testing.T) {
	original := []interface{}{
		map[string]interface{}{
			"turn_sequence": float64(1),
			"content":       strings.Repeat("a", 1000),
		},
	}

	// Store original content
	originalMap := original[0].(map[string]interface{})
	originalContent := originalMap["content"].(string)

	// Truncate
	TruncateMessageContent(original, 500)

	// Check original is unchanged
	afterContent := originalMap["content"].(string)
	if afterContent != originalContent {
		t.Error("TruncateMessageContent mutated the original message")
	}

	if len(afterContent) != 1000 {
		t.Errorf("original content length changed from 1000 to %d", len(afterContent))
	}
}

// TestApplyContentSummary_Immutability tests that original messages are not mutated
func TestApplyContentSummary_Immutability(t *testing.T) {
	original := []interface{}{
		map[string]interface{}{
			"turn_sequence": float64(1),
			"content":       strings.Repeat("a", 200),
			"extra_field":   "value",
		},
	}

	// Store original
	originalMap := original[0].(map[string]interface{})
	originalContent := originalMap["content"].(string)

	// Apply summary
	ApplyContentSummary(original, 100)

	// Check original is unchanged
	afterContent := originalMap["content"].(string)
	if afterContent != originalContent {
		t.Error("ApplyContentSummary mutated the original message")
	}

	if _, exists := originalMap["extra_field"]; !exists {
		t.Error("ApplyContentSummary removed fields from original")
	}
}

// TestTruncateMessageContent_NestedStructure was removed: it was byte-identical to
// internal/mcp/filters/filters_test.go's function of the same name, and the cmd-level
// TruncateMessageContent is a pure pass-through to filterspkg.TruncateMessageContent
// (cmd/mcp-server/filters.go), so the cmd copy only re-tested the library. The nested
// behavior remains covered by the library test; this package keeps its delegation and
// immutability coverage below.

// TestTruncateMessageContent_NestedImmutability tests that nested original messages are not mutated
func TestTruncateMessageContent_NestedImmutability(t *testing.T) {
	original := []interface{}{
		map[string]interface{}{
			"type": "user",
			"message": map[string]interface{}{
				"content": strings.Repeat("z", 1000),
				"role":    "user",
			},
		},
	}

	// Store original content
	originalMap := original[0].(map[string]interface{})
	originalMsg := originalMap["message"].(map[string]interface{})
	originalContent := originalMsg["content"].(string)

	// Truncate
	TruncateMessageContent(original, 100)

	// Check original is unchanged
	afterContent := originalMsg["content"].(string)
	if afterContent != originalContent {
		t.Error("TruncateMessageContent mutated the original nested message content")
	}

	if len(afterContent) != 1000 {
		t.Errorf("original content length changed from 1000 to %d", len(afterContent))
	}
}

// TestContentSummaryIncludesSessionID verifies session_id is included in content summary output
func TestContentSummaryIncludesSessionID(t *testing.T) {
	messages := []interface{}{
		map[string]interface{}{
			"sessionId": "abc-session-123",
			"type":      "user",
			"timestamp": "2026-03-09T10:00:00Z",
			"uuid":      "uuid-001",
			"message": map[string]interface{}{
				"role":    "user",
				"content": "hello world",
			},
		},
		map[string]interface{}{
			"sessionId": "abc-session-123",
			"type":      "user",
			"timestamp": "2026-03-09T10:01:00Z",
			"uuid":      "uuid-002",
			"message": map[string]interface{}{
				"role":    "user",
				"content": "second message",
			},
		},
	}
	result := ApplyContentSummary(messages, 100)
	if len(result) != 2 {
		t.Fatalf("expected 2 results, got %d", len(result))
	}
	for i, r := range result {
		m, ok := r.(map[string]interface{})
		if !ok {
			t.Fatalf("result[%d] is not a map", i)
		}
		sessionID, ok := m["session_id"]
		if !ok {
			t.Errorf("result[%d] missing session_id field", i)
		}
		if sessionID != "abc-session-123" {
			t.Errorf("result[%d] session_id = %q, want %q", i, sessionID, "abc-session-123")
		}
	}
}

// TestApplyContentSummaryPreviewLength tests preview length parameter for ApplyContentSummary
func TestApplyContentSummaryPreviewLength(t *testing.T) {
	longASCII := strings.Repeat("a", 200)
	longCJK := "你好世界测试内容ABCDE" // 9 CJK + 5 ASCII = 14 runes

	tests := []struct {
		name          string
		messages      []interface{}
		previewLength int
		wantMaxRunes  int
		wantPreview   string
		wantEllipsis  bool
	}{
		{
			name: "previewLength=30 truncates to 30 runes",
			messages: []interface{}{
				map[string]interface{}{"content": longASCII},
			},
			previewLength: 30,
			wantMaxRunes:  30,
			wantEllipsis:  true,
		},
		{
			name: "previewLength=0 falls back to DefaultPreviewLength",
			messages: []interface{}{
				map[string]interface{}{"content": longASCII},
			},
			previewLength: 0,
			wantMaxRunes:  DefaultPreviewLength,
			wantEllipsis:  true,
		},
		{
			name: "previewLength=-1 falls back to DefaultPreviewLength",
			messages: []interface{}{
				map[string]interface{}{"content": longASCII},
			},
			previewLength: -1,
			wantMaxRunes:  DefaultPreviewLength,
			wantEllipsis:  true,
		},
		{
			name: "ASCII content previewLength=5 truncates to 5 chars plus ellipsis",
			messages: []interface{}{
				map[string]interface{}{"content": "Hello World"},
			},
			previewLength: 5,
			wantPreview:   "Hello...",
			wantEllipsis:  true,
		},
		{
			name: "CJK content previewLength=5 exactly 5 Chinese chars no mid-rune cut",
			messages: []interface{}{
				map[string]interface{}{"content": longCJK},
			},
			previewLength: 5,
			wantMaxRunes:  5,
			wantEllipsis:  true,
		},
		{
			name: "content shorter than previewLength returned in full no ellipsis",
			messages: []interface{}{
				map[string]interface{}{"content": "short"},
			},
			previewLength: 30,
			wantPreview:   "short",
			wantEllipsis:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ApplyContentSummary(tt.messages, tt.previewLength)
			if len(result) != len(tt.messages) {
				t.Fatalf("expected %d results, got %d", len(tt.messages), len(result))
			}
			m, ok := result[0].(map[string]interface{})
			if !ok {
				t.Fatal("expected map result")
			}
			preview, _ := m["content_preview"].(string)

			if tt.wantPreview != "" {
				if preview != tt.wantPreview {
					t.Errorf("expected preview=%q, got %q", tt.wantPreview, preview)
				}
			}

			if tt.wantMaxRunes > 0 {
				runeCount := len([]rune(preview))
				// subtract 3 for "..." if ellipsis
				if tt.wantEllipsis {
					// preview ends with "..." so actual content runes = runeCount - 3
					if !strings.HasSuffix(preview, "...") {
						t.Errorf("expected ellipsis in preview %q", preview)
					}
					contentRunes := len([]rune(strings.TrimSuffix(preview, "...")))
					if contentRunes != tt.wantMaxRunes {
						t.Errorf("expected %d content runes, got %d (preview=%q)", tt.wantMaxRunes, contentRunes, preview)
					}
				} else {
					if runeCount > tt.wantMaxRunes {
						t.Errorf("expected ≤%d runes, got %d (preview=%q)", tt.wantMaxRunes, runeCount, preview)
					}
				}
			}

			// Verify valid UTF-8
			for i, r := range preview {
				if r == '\uFFFD' {
					t.Errorf("invalid UTF-8 at rune index %d in preview %q", i, preview)
				}
			}

			if tt.wantEllipsis && tt.wantPreview == "" {
				if !strings.HasSuffix(preview, "...") {
					t.Errorf("expected preview to end with '...', got %q", preview)
				}
			}
			if !tt.wantEllipsis {
				if strings.HasSuffix(preview, "...") {
					t.Errorf("expected no ellipsis in preview %q", preview)
				}
			}
		})
	}
}

// TestApplyContentSummaryPreviewLength_Default regression: previewLength=100 matches current behavior
func TestApplyContentSummaryPreviewLength_Default(t *testing.T) {
	content := strings.Repeat("a", 200)
	messages := []interface{}{
		map[string]interface{}{"content": content},
	}

	result := ApplyContentSummary(messages, 100)
	if len(result) == 0 {
		t.Fatal("expected 1 result")
	}
	m := result[0].(map[string]interface{})
	preview, _ := m["content_preview"].(string)
	expected := strings.Repeat("a", 100) + "..."
	if preview != expected {
		t.Errorf("expected preview=%q, got %q", expected, preview)
	}
}

// TestTruncateJSONL tests truncation with JSONL input/output
func TestTruncateJSONL(t *testing.T) {
	jsonlInput := `{"turn_sequence":1,"timestamp":"2025-10-06T12:00:00Z","content":"` + strings.Repeat("a", 1000) + `"}
{"turn_sequence":2,"timestamp":"2025-10-06T12:01:00Z","content":"short"}`

	// Parse JSONL to messages
	lines := strings.Split(strings.TrimSpace(jsonlInput), "\n")
	var messages []interface{}
	for _, line := range lines {
		var obj interface{}
		if err := json.Unmarshal([]byte(line), &obj); err != nil {
			t.Fatalf("failed to parse JSONL: %v", err)
		}
		messages = append(messages, obj)
	}

	// Truncate
	truncated := TruncateMessageContent(messages, 500)

	// Verify first message is truncated
	msg1 := truncated[0].(map[string]interface{})
	content1 := msg1["content"].(string)
	if len(content1) != 515 { // 500 + "... [TRUNCATED]" (15 chars)
		t.Errorf("expected truncated content length=515, got %d", len(content1))
	}

	truncatedFlag := msg1["content_truncated"].(bool)
	if !truncatedFlag {
		t.Error("expected content_truncated=true")
	}

	// Verify second message is not truncated
	msg2 := truncated[1].(map[string]interface{})
	content2 := msg2["content"].(string)
	if content2 != "short" {
		t.Errorf("expected content=short, got %s", content2)
	}

	if _, exists := msg2["content_truncated"]; exists {
		t.Error("second message should not have content_truncated field")
	}
}
