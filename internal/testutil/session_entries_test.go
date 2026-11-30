package testutil

import "testing"

func TestTextEntry(t *testing.T) {
	entry := TextEntry("uuid-1", "user", "hello", "2025-10-02T10:00:00.000Z")

	if entry.Type != "user" {
		t.Errorf("expected type user, got %q", entry.Type)
	}
	if entry.UUID != "uuid-1" {
		t.Errorf("expected uuid-1, got %q", entry.UUID)
	}
	if entry.Timestamp != "2025-10-02T10:00:00.000Z" {
		t.Errorf("expected timestamp, got %q", entry.Timestamp)
	}
	if entry.Message == nil {
		t.Fatal("expected message, got nil")
	}
	if entry.Message.Role != "user" {
		t.Errorf("expected message role user, got %q", entry.Message.Role)
	}
	if len(entry.Message.Content) != 1 {
		t.Fatalf("expected 1 content block, got %d", len(entry.Message.Content))
	}
	block := entry.Message.Content[0]
	if block.Type != "text" || block.Text != "hello" {
		t.Errorf("unexpected content block: %+v", block)
	}
}
