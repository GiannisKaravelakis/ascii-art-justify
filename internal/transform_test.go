package internal

import (
	"strings"
	"testing"
)

func TestAlignBlock(t *testing.T) {
	block := Block{Lines: []string{"abc", "def"}, Width: 3}

	// Test center
	result := alignBlock(block, 10, "center")
	expected := []string{"   abc    ", "   def    "}
	if len(result) != len(expected) {
		t.Fatalf("expected %d lines, got %d", len(expected), len(result))
	}
	for i, line := range result {
		if line != expected[i] {
			t.Errorf("line %d: got %q, want %q", i, line, expected[i])
		}
	}

	// Test left
	result = alignBlock(block, 10, "left")
	expected = []string{"abc       ", "def       "}
	for i, line := range result {
		if line != expected[i] {
			t.Errorf("line %d: got %q, want %q", i, line, expected[i])
		}
	}

	// Test right
	result = alignBlock(block, 10, "right")
	expected = []string{"       abc", "       def"}
	for i, line := range result {
		if line != expected[i] {
			t.Errorf("line %d: got %q, want %q", i, line, expected[i])
		}
	}
}

func TestRenderWord(t *testing.T) {
	asciiMap := map[rune][]string{
		'a': {"a1", "a2", "a3", "a4", "a5", "a6", "a7", "a8"},
		'b': {"b1", "b2", "b3", "b4", "b5", "b6", "b7", "b8"},
	}

	block := renderWord("ab", asciiMap)
	expectedLines := []string{
		"a1b1", "a2b2", "a3b3", "a4b4", "a5b5", "a6b6", "a7b7", "a8b8",
	}
	if len(block.Lines) != len(expectedLines) {
		t.Fatalf("expected %d lines, got %d", len(expectedLines), len(block.Lines))
	}
	for i, line := range block.Lines {
		if line != expectedLines[i] {
			t.Errorf("line %d: got %q, want %q", i, line, expectedLines[i])
		}
	}
	if block.Width != len("a1b1") {
		t.Errorf("expected width %d, got %d", len("a1b1"), block.Width)
	}
}

func TestTransformAndAlign(t *testing.T) {
	asciiMap := map[rune][]string{
		'h': {"h1", "h2", "h3", "h4", "h5", "h6", "h7", "h8"},
		'e': {"e1", "e2", "e3", "e4", "e5", "e6", "e7", "e8"},
		'l': {"l1", "l2", "l3", "l4", "l5", "l6", "l7", "l8"},
		'o': {"o1", "o2", "o3", "o4", "o5", "o6", "o7", "o8"},
	}

	result := TransformAndAlign("hello", asciiMap, 20, "center")
	lines := strings.Split(strings.TrimSuffix(result, "\n"), "\n")
	if len(lines) != 8 {
		t.Fatalf("expected 8 lines, got %d", len(lines))
	}
	// Check that each line is centered, assuming width of "h1e1l1l1o1" is 10, so pad 5 on each side for total 20
	expectedWidth := len("h1e1l1l1o1")
	pad := (20 - expectedWidth) / 2
	padding := strings.Repeat(" ", pad)
	for _, line := range lines {
		if !strings.HasPrefix(line, padding) || !strings.HasSuffix(line, padding) {
			t.Errorf("line not centered: %q", line)
		}
	}
}
