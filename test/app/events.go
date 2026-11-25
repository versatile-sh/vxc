package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"github.com/versatile-sh/vxc/test/cost"
	"github.com/versatile-sh/vxc/test/trace"
)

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

func events(stream []byte) []event {
	var out []event
	for line := range bytes.SplitSeq(stream, []byte("\n")) {
		var e event
		if json.Unmarshal(line, &e) == nil && e.Action != "" {
			out = append(out, e)
		}
	}
	return out
}

func recordTests(book *cost.Book, tr *trace.Trace, pkg string, evs []event) {
	run, skipped := 0, 0
	for _, e := range evs {
		switch {
		case e.Test == "":
		case e.Action == "pass" || e.Action == "fail":
			book.RecordTest(pkg, e.Test, e.Elapsed, e.Action == "pass")
			run++
		case e.Action == "skip":
			skipped++
		}
	}
	tr.Tests(pkg, run, skipped)
}

func text(evs []event, verbose bool) []byte {
	failed := map[string]bool{}
	for _, e := range evs {
		switch {
		case e.Test == "":
		case e.Action == "run" || e.Action == "fail":
			failed[e.Test] = true
		case e.Action == "pass" || e.Action == "skip":
			delete(failed, e.Test)
		}
	}
	var b bytes.Buffer
	for _, e := range evs {
		if e.Action == "build-output" {
			b.WriteString(e.Output)
			continue
		}
		if e.Action != "output" {
			continue
		}
		top, _, _ := strings.Cut(e.Test, "/")
		switch {
		case e.Test == "" && (strings.HasPrefix(e.Output, "ok  \t") || strings.HasPrefix(e.Output, "FAIL\t")):
			continue
		case verbose:
		case e.Test == "" && (e.Output == "PASS\n" || strings.HasPrefix(e.Output, "=== ")):
			continue
		case e.Test != "" && !failed[e.Test] && !failed[top]:
			continue
		case strings.HasPrefix(e.Output, "=== "):
			continue
		}
		b.WriteString(e.Output)
	}
	return b.Bytes()
}
