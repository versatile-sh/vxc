package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"github.com/versatile-sh/vxc/test/app/test2json"
)

const portedGo = "go1.27."

type converter func(pkg string, out *bytes.Buffer) (io.Writer, func() error, error)

func inProcess(pkg string, out *bytes.Buffer) (io.Writer, func() error, error) {
	c := test2json.NewConverter(out, pkg, test2json.Timestamp)
	return c, c.Close, nil
}

func externalConverter(ctx context.Context, tool func() (string, error)) converter {
	return func(pkg string, out *bytes.Buffer) (io.Writer, func() error, error) {
		path, err := tool()
		if err != nil {
			return nil, nil, err
		}
		cmd := exec.CommandContext(ctx, path, "-t", "-p", pkg)
		in, err := cmd.StdinPipe()
		if err != nil {
			return nil, nil, err
		}
		cmd.Stdout, cmd.Stderr = out, out
		if err := cmd.Start(); err != nil {
			return nil, nil, err
		}
		return in, func() error {
			in.Close()
			return cmd.Wait()
		}, nil
	}
}

func pickConverter(ctx context.Context, root string, env map[string]string) converter {
	if strings.HasPrefix(env["GOVERSION"], portedGo) {
		return inProcess
	}
	return externalConverter(ctx, test2jsonTool(ctx, root, env))
}

func test2jsonTool(ctx context.Context, root string, env map[string]string) func() (string, error) {
	return sync.OnceValues(func() (string, error) {
		key := sha256.Sum256([]byte(strings.Join([]string{env["GOROOT"], env["GOVERSION"], env["GOCACHE"], env["GOFLAGS"], env["GOEXPERIMENT"]}, "\x00")))
		file := ""
		if root != "" {
			file = filepath.Join(root, "test2json-"+hex.EncodeToString(key[:8]))
			if raw, err := os.ReadFile(file); err == nil {
				if p := string(raw); filepath.IsAbs(p) {
					if st, err := os.Stat(p); err == nil && st.Mode().IsRegular() {
						return p, nil
					}
				}
			}
		}
		out, err := exec.CommandContext(ctx, "go", "tool", "-n", "test2json").Output()
		path := strings.TrimSpace(string(out))
		if err == nil && file != "" && os.MkdirAll(root, 0o750) == nil {
			if tmp, err := os.CreateTemp(root, ".test2json-"); err == nil {
				_, werr := tmp.WriteString(path)
				if tmp.Close() == nil && werr == nil && os.Rename(tmp.Name(), file) == nil {
					return path, nil
				}
				os.Remove(tmp.Name())
			}
		}
		return path, err
	})
}
