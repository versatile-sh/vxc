package migrate_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/versatile-sh/vxc/fmt/config"
	"github.com/versatile-sh/vxc/fmt/migrate"
)

func TestMigrateWriteCreatesAReadableFile(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, ".golangci.yml", "version: \"2\"\nformatters:\n  enable: [gofmt]\n")
	if err := migrate.Run([]string{"-write", dir}, &bytes.Buffer{}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(filepath.Join(dir, config.FileName))
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm()&0o044 != 0o044 {
		t.Fatalf("%s mode %v, want 0644 before the umask", config.FileName, st.Mode())
	}
}
