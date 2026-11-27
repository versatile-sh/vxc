// Command gosum prints the go.sum lines of a module directory as the Go proxy would serve it at a version: gosum <module path> <version> <dir> <repository root>.
// A module without its own LICENSE gets the root one, as the go command does when it zips a subdirectory module.
package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"golang.org/x/mod/module"
	"golang.org/x/mod/sumdb/dirhash"
	"golang.org/x/mod/zip"
)

func main() {
	path, version, dir, root := os.Args[1], os.Args[2], os.Args[3], os.Args[4]
	zipDir, err := withLicense(dir, root)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer os.RemoveAll(zipDir)
	var buf bytes.Buffer
	if err := zip.CreateFromDir(&buf, module.Version{Path: path, Version: version}, zipDir); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	tmp := filepath.Join(os.TempDir(), "gosum.zip")
	if err := os.WriteFile(tmp, buf.Bytes(), 0o600); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer os.Remove(tmp)
	zipSum, err := dirhash.HashZip(tmp, dirhash.Hash1)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	modSum, err := dirhash.Hash1([]string{"go.mod"}, func(string) (io.ReadCloser, error) { return os.Open(filepath.Join(dir, "go.mod")) })
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("%s %s %s\n%s %s/go.mod %s\n", path, version, zipSum, path, version, modSum)
}

func withLicense(dir, root string) (string, error) {
	tmp, err := os.MkdirTemp("", "gosum-tree-")
	if err != nil {
		return "", err
	}
	if err := os.CopyFS(tmp, os.DirFS(dir)); err != nil {
		return "", err
	}
	if _, err := os.Stat(filepath.Join(dir, "LICENSE")); err == nil {
		return tmp, nil
	}
	lic, err := os.ReadFile(filepath.Join(root, "LICENSE"))
	if err != nil {
		return tmp, nil
	}
	return tmp, os.WriteFile(filepath.Join(tmp, "LICENSE"), lic, 0o644)
}
