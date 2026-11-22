package shallow

import (
	"os"
	"path/filepath"
	"testing"
)

func globFiles(pattern string) ([]string, error) { return filepath.Glob(pattern) }

func readFile(path string) ([]byte, error) { return os.ReadFile(path) }

func fixture(t *testing.T, path string) []byte {
	t.Helper()
	src, err := readFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return src
}
