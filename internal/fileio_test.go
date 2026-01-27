package internal

import (
	"os"
	"testing"
)

func TestWriteFile(t *testing.T) {
	path := t.TempDir() + "/testfile.txt"
	content := "hello world"
	err := WriteFile(path, content)
	if err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if string(data) != content {
		t.Errorf("Expected %q, got %q", content, string(data))
	}
}
