package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/versatile-sh/vxc/test/cost"
	"github.com/versatile-sh/vxc/test/internal/testjson"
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

func afterFirst(f func()) func() {
	return starting(func(g func()) { go g() }, f)
}

func starting(spawn func(func()), f func()) func() {
	return sync.OnceFunc(func() { spawn(f) })
}

var test2jsonStarts atomic.Int64

type startConv func(out *bytes.Buffer) (in io.Writer, finish func() error, err error)

type jsonConv struct {
	tool func() (string, error)
}

func newJSONConv(ctx context.Context, root string, env map[string]string) jsonConv {
	if goMinor(env["GOVERSION"]) == testjson.GoVersion {
		return jsonConv{}
	}
	return jsonConv{tool: test2jsonTool(ctx, root, env)}
}

func goMinor(version string) string {
	if !strings.HasPrefix(version, "go") {
		return ""
	}
	parts := strings.SplitN(version, ".", 3)
	if len(parts) < 2 {
		return ""
	}
	return parts[0] + "." + strings.TrimRightFunc(parts[1], func(r rune) bool { return r < '0' || r > '9' })
}

func (c jsonConv) ready() error {
	if c.tool == nil {
		return nil
	}
	_, err := c.tool()
	return err
}

func (c jsonConv) starter(ctx context.Context, pkg string) startConv {
	if c.tool == nil {
		return func(out *bytes.Buffer) (io.Writer, func() error, error) {
			cv := testjson.New(out, pkg, time.Now)
			return cv, cv.Close, nil
		}
	}
	return func(out *bytes.Buffer) (io.Writer, func() error, error) {
		path, err := c.tool()
		if err != nil {
			return nil, nil, err
		}
		return toolConv(exec.CommandContext(ctx, path, "-t", "-p", pkg))(out)
	}
}

func toolConv(conv *exec.Cmd) startConv {
	return func(out *bytes.Buffer) (io.Writer, func() error, error) {
		in, err := conv.StdinPipe()
		if err != nil {
			return nil, nil, err
		}
		conv.Stdout, conv.Stderr = out, out
		if err := conv.Start(); err != nil {
			return nil, nil, err
		}
		test2jsonStarts.Add(1)
		return in, func() error {
			in.Close()
			return conv.Wait()
		}, nil
	}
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
	var b bytes.Buffer
	held, open := map[string]*bytes.Buffer{}, map[string]*bytes.Buffer{}
	hold := func(test string) *bytes.Buffer {
		if held[test] == nil {
			held[test] = &bytes.Buffer{}
		}
		return held[test]
	}
	last, logging := "", map[string]bool{}
	for _, e := range evs {
		if e.Action == "build-output" {
			b.WriteString(e.Output)
			continue
		}
		if e.Action != "output" {
			continue
		}
		out, dst := e.Output, &b
		isLog := e.Test != "" && open[e.Test] == nil && logLine(out, logging[e.Test])
		if open[e.Test] == nil {
			logging[e.Test] = isLog
		}
		switch {
		case open[e.Test] != nil:
			dst = open[e.Test]
		case e.Test == "" && (strings.HasPrefix(out, "ok  \t") || strings.HasPrefix(out, "FAIL\t")):
			continue
		case e.Test == "":
			if !verbose && (out == "PASS\n" || strings.HasPrefix(out, "=== ")) {
				continue
			}
		case strings.HasPrefix(out, "=== NAME"):
			continue
		case strings.HasPrefix(out, "=== "):
			if !verbose {
				continue
			}
			last = e.Test
		case strings.HasPrefix(out, "--- "):
			body := held[e.Test]
			delete(held, e.Test)
			if !verbose && !strings.HasPrefix(out, "--- FAIL: ") {
				continue
			}
			if body != nil {
				out += body.String()
			}
			if i := strings.LastIndexByte(e.Test, '/'); i >= 0 {
				dst, out = hold(e.Test[:i]), indent(out)
			} else {
				last = e.Test
			}
		case isLog:
			switch {
			case !verbose:
				dst = hold(e.Test)
			case last != "" && last != e.Test:
				b.WriteString("=== NAME  " + e.Test + "\n")
			}
			if verbose {
				last = e.Test
			}
		}
		delete(open, e.Test)
		if e.Test != "" && !strings.HasSuffix(out, "\n") {
			open[e.Test] = dst
		}
		dst.WriteString(out)
	}
	return b.Bytes()
}

func indent(s string) string {
	return "    " + strings.ReplaceAll(strings.TrimSuffix(s, "\n"), "\n", "\n    ") + "\n"
}

func logLine(s string, inLog bool) bool {
	if inLog && strings.HasPrefix(s, "        ") && !strings.HasPrefix(strings.TrimLeft(s, " "), "--- ") {
		return true
	}
	rest, indented := strings.CutPrefix(s, "    ")
	head, _, found := strings.Cut(rest, ": ")
	i := strings.LastIndexByte(head, ':')
	if !indented || !found || i <= 0 || strings.ContainsAny(head, " \t") {
		return false
	}
	_, err := strconv.Atoi(head[i+1:])
	return err == nil
}
