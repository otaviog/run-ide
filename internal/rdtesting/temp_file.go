package rdtesting

import (
	"os"
	"path/filepath"
	"testing"
)

// writeTempFile writes content to a file in a temp dir and returns its path.
func WriteTempFile(t *testing.T, file_ext, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "run"+file_ext)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("Expected no error writing fixture, but got: %v", err)
	}
	return path
}
