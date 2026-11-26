package usetestingset

import (
	"context"
	"os"
	"testing"
)

func TestA(t *testing.T) {
	_, _ = os.MkdirTemp("", "x")
	_ = os.Setenv("A", "b")
	_ = os.Chdir("/")
	_, _ = os.CreateTemp("", "x")
	_ = os.TempDir()         // want `os\.TempDir\(\) could be replaced by t\.TempDir\(\) in TestA`
	_ = context.Background() // want `context\.Background\(\) could be replaced by t\.Context\(\) in TestA`
	_ = context.TODO()       // want `context\.TODO\(\) could be replaced by t\.Context\(\) in TestA`
}
