package usetesting

import (
	"context"
	"os"
	"testing"
)

func TestA(t *testing.T) {
	_, _ = os.MkdirTemp("", "x")  // want `os\.MkdirTemp\(\) could be replaced by t\.TempDir\(\) in TestA`
	_ = os.Setenv("A", "b")       // want `os\.Setenv\(\) could be replaced by t\.Setenv\(\) in TestA`
	_ = os.Chdir("/")             // want `os\.Chdir\(\) could be replaced by t\.Chdir\(\) in TestA`
	_, _ = os.CreateTemp("", "x") // want `os\.CreateTemp\("", \.\.\.\) could be replaced by os\.CreateTemp\(t\.TempDir\(\), \.\.\.\) in TestA`
	_ = os.TempDir()
	_ = context.Background()
	_ = context.TODO()
}
