// Command gosum prints the go.sum lines of a module directory as the Go proxy would serve it at a version: gosum <module path> <version> <dir> <repository root> [<proxy dir>], or gosum proxy <proxy dir> <version> <repository root> <module dir>... to lay the directories out as a file module proxy.
// With a proxy dir it also writes the module there as a file GOPROXY serves it, so a build can resolve the version without a tag.
// A module without its own LICENSE gets the root one, as the go command does when it zips a subdirectory module.
package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"
	"golang.org/x/mod/sumdb/dirhash"
	"golang.org/x/mod/zip"
)

func main() {
	if os.Args[1] == "proxy" {
		if err := writeProxy(os.Args[2], os.Args[3], os.Args[4], os.Args[5:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	path, version, dir, root := os.Args[1], os.Args[2], os.Args[3], os.Args[4]
	proxy := ""
	if len(os.Args) > 5 {
		proxy = os.Args[5]
	}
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
	if proxy != "" {
		if err := serve(proxy, path, version, dir, buf.Bytes()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	fmt.Printf("%s %s %s\n%s %s/go.mod %s\n", path, version, zipSum, path, version, modSum)
}

func serve(proxy, path, version, dir string, zipped []byte) error {
	escaped, err := module.EscapePath(path)
	if err != nil {
		return err
	}
	gomod, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		return err
	}
	at := filepath.Join(proxy, filepath.FromSlash(escaped), "@v")
	if err := os.MkdirAll(at, 0o755); err != nil {
		return err
	}
	files := map[string][]byte{
		version + ".zip":  zipped,
		version + ".mod":  gomod,
		version + ".info": []byte(fmt.Sprintf(`{"Version":%q,"Time":"2026-01-01T00:00:00Z"}`, version)),
		"list":            []byte(version + "\n"),
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(at, name), data, 0o644); err != nil {
			return err
		}
	}
	return nil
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

func writeProxy(proxy, version, root string, dirs []string) error {
	for _, dir := range dirs {
		src, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err != nil {
			return err
		}
		mv := module.Version{Path: modfile.ModulePath(src), Version: version}
		zipDir, err := withLicense(dir, root)
		if err != nil {
			return err
		}
		var buf bytes.Buffer
		err = zip.CreateFromDir(&buf, mv, zipDir)
		os.RemoveAll(zipDir)
		if err != nil {
			return err
		}
		out := filepath.Join(proxy, mv.Path, "@v")
		if err := os.MkdirAll(out, 0o755); err != nil {
			return err
		}
		files := map[string][]byte{
			version + ".zip":  buf.Bytes(),
			version + ".mod":  src,
			version + ".info": []byte(`{"Version":"` + version + `","Time":"2026-01-01T00:00:00Z"}`),
			"list":            []byte(version + "\n"),
		}
		for name, data := range files {
			if err := os.WriteFile(filepath.Join(out, name), data, 0o644); err != nil {
				return err
			}
		}
	}
	return nil
}
