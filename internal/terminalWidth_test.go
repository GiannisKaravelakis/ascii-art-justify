package internal

import "testing"

func TestTerminalWidth(t *testing.T) {
	width, err := TerminalWidth()
	if err == nil && width <= 0 {
		t.Errorf("Expected positive width when no error, got %d", width)
	}
}
