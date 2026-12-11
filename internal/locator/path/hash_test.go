package path

import (
	"testing"
)

func TestPathToHash(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "basic path",
			input:    "/home/yale/work/myproject",
			expected: "-home-yale-work-myproject",
		},
		{
			name:     "trailing slash",
			input:    "/home/yale/work/myproject/",
			expected: "-home-yale-work-myproject-",
		},
		{
			name:     "single directory",
			input:    "/project",
			expected: "-project",
		},
		{
			name:     "relative path",
			input:    "home/yale/work",
			expected: "home-yale-work",
		},
		{
			name:     "empty string",
			input:    "",
			expected: "",
		},
		{
			name:     "Windows absolute path",
			input:    "C:/Users/yale/work/myproject",
			expected: "C--Users-yale-work-myproject",
		},
		{
			name:     "Windows path with backslashes",
			input:    `C:\Users\yale\work\myproject`,
			expected: "C--Users-yale-work-myproject",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := PathToHash(tt.input)
			if result != tt.expected {
				t.Errorf("PathToHash(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}
