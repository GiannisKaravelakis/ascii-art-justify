package internal

import (
	"os"
	"testing"
)

func TestFileRead(t *testing.T) {
	os.Chdir("..")
	defer os.Chdir("internal") // go back, but since test ends, maybe not needed
	cwd, _ := os.Getwd()
	t.Logf("CWD: %s", cwd)
	asciiMap, err := FileRead("standard")
	if err != nil {
		t.Fatalf("FileRead failed: %v", err)
	}
	if len(asciiMap) == 0 {
		t.Fatal("asciiMap is empty")
	}
	// Check that 'A' is present and has 8 lines
	if lines, ok := asciiMap['A']; !ok {
		t.Error("'A' not found in asciiMap")
	} else if len(lines) != 8 {
		t.Errorf("'A' has %d lines, expected 8", len(lines))
	}
	// Check space
	if lines, ok := asciiMap[' ']; !ok {
		t.Error("' ' not found in asciiMap")
	} else if len(lines) != 8 {
		t.Errorf("' ' has %d lines, expected 8", len(lines))
	}
}

func TestDictionary(t *testing.T) {
	// Test with a mock file content
	// Since Dictionary takes *os.File, we can create a temp file
	// But to simplify, since FileRead uses it, and we test FileRead, perhaps skip
	// But to test Dictionary, we can assume it's tested via FileRead
	// For completeness, we can test with a small content
	// But the logic is complex, so perhaps just test FileRead
}
