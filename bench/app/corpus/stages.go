package corpus

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"golang.org/x/tools/txtar"

	"github.com/versatile-sh/vxc/bench/conformance"
)

// Statuses of one tool against one peer on one module.
const (
	Pass    = "pass"
	Diff    = "diff"
	Crash   = "crash"
	Timeout = "timeout"
	Skip    = "skip"
)

// Result is one tool against one peer on one module.
type Result struct {
	Module    string   `json:"module"`
	Version   string   `json:"version"`
	Tool      string   `json:"tool"`
	Peer      string   `json:"peer"`
	Status    string   `json:"status"`
	Files     int      `json:"files,omitempty"`
	Equal     int      `json:"equal,omitempty"`
	Divergent int      `json:"divergent,omitempty"`
	Crashes   int      `json:"crashes,omitempty"`
	Diffs     []string `json:"diffs,omitempty"`
	Detail    string   `json:"detail,omitempty"`
	Secs      float64  `json:"secs"`
}

const maxFile = 3 << 20

func goFilesOf(dir string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == ".git" {
			return filepath.SkipDir
		}
		if d.Type().IsRegular() && strings.HasSuffix(d.Name(), ".go") {
			if info, err := d.Info(); err == nil && info.Size() <= maxFile {
				out = append(out, path)
			}
		}
		return nil
	})
	return out, err
}

func observeSafe(ctx context.Context, side conformance.Side, dir string, s *conformance.Scenario) (o conformance.Observation, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return side.Run(ctx, dir, s)
}

func firstDiff(a, b []string) string {
	for i := 0; i < max(len(a), len(b)); i++ {
		var x, y string
		if i < len(a) {
			x = a[i]
		}
		if i < len(b) {
			y = b[i]
		}
		if x != y {
			return fmt.Sprintf("vxc: %.160s | peer: %.160s", x, y)
		}
	}
	return ""
}

// StageParse compares vxc_parser with go/parser on every Go file of dir: the printed tree or the first error.
func StageParse(ctx context.Context, dir string, r *Result) error {
	files, err := goFilesOf(dir)
	if err != nil {
		return err
	}
	vxc, peer := conformance.VxcParser(), conformance.GoParser()
	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		rel, _ := filepath.Rel(dir, path)
		s := &conformance.Scenario{Files: []txtar.File{{Name: "f.go", Data: data}}}
		r.Files++
		a, aerr := observeSafe(ctx, vxc, "", s)
		b, berr := observeSafe(ctx, peer, "", s)
		switch {
		case aerr != nil:
			r.Crashes++
			r.Diffs = appendCapped(r.Diffs, rel+": vxc_parser "+aerr.Error())
		case berr != nil:
			r.Crashes++
			r.Diffs = appendCapped(r.Diffs, rel+": go/parser "+berr.Error())
		case a.Class != b.Class || !slices.Equal(a.Lines, b.Lines):
			r.Divergent++
			r.Diffs = appendCapped(r.Diffs, rel+": class vxc "+a.Class+", peer "+b.Class+": "+firstDiff(a.Lines, b.Lines))
		default:
			r.Equal++
		}
	}
	return nil
}

func appendCapped(l []string, s string) []string {
	if len(l) < 20 {
		return append(l, s)
	}
	return l
}

// StageLoad compares kit/load with go list -e -deps -test -json on the module at dir, offline.
func StageLoad(ctx context.Context, dir string, r *Result) error {
	base := os.Environ()
	s := &conformance.Scenario{Env: []string{"GOFLAGS=-mod=mod"}}
	vxc, peer := conformance.KitLoad(base), conformance.GoList(base)
	a, aerr := observeSafe(ctx, vxc, dir, s)
	b, berr := observeSafe(ctx, peer, dir, s)
	r.Files = len(b.Lines)
	switch {
	case aerr != nil:
		r.Crashes++
		r.Detail = "kit/load: " + aerr.Error()
	case berr != nil:
		r.Detail = "go list: " + berr.Error()
		r.Crashes++
	default:
		a.Lines, b.Lines = slices.Compact(slices.Sorted(slices.Values(a.Lines))), slices.Compact(slices.Sorted(slices.Values(b.Lines)))
		r.Detail = fmt.Sprintf("kit/load %s, go list %s", a.Class, b.Class)
		for i := range a.Lines {
			a.Lines[i] = strings.ReplaceAll(a.Lines[i], dir, ".")
		}
		for i := range b.Lines {
			b.Lines[i] = strings.ReplaceAll(b.Lines[i], dir, ".")
		}
		if a.Class == b.Class && slices.Equal(a.Lines, b.Lines) {
			r.Equal = len(b.Lines)
			return nil
		}
		only := func(x, y []string) []string {
			var out []string
			for _, l := range x {
				if _, ok := slices.BinarySearch(y, l); !ok {
					out = append(out, l)
				}
			}
			return out
		}
		ov, op := only(a.Lines, b.Lines), only(b.Lines, a.Lines)
		r.Divergent = max(len(ov), len(op), 1)
		r.Equal = len(b.Lines) - len(op)
		for i := 0; i < max(min(len(ov), 5), min(len(op), 5)); i++ {
			var x, y string
			if i < len(ov) {
				x = ov[i]
			}
			if i < len(op) {
				y = op[i]
			}
			r.Diffs = append(r.Diffs, fmt.Sprintf("only vxc: %.200s | only go list: %.200s", x, y))
		}
		r.Detail += "; class vxc " + a.Class + ", go list " + b.Class
	}
	return nil
}

// RunStage runs a named in-process stage and times it.
func RunStage(ctx context.Context, name, dir string) (Result, error) {
	r := Result{Tool: name}
	start := time.Now()
	var err error
	switch name {
	case "parse":
		err = StageParse(ctx, dir, &r)
	case "load":
		err = StageLoad(ctx, dir, &r)
	case "select":
		err = StageSelect(ctx, dir, os.Getenv("VXTEST_BIN"), &r)
	case "exec":
		err = StageExec(ctx, dir, os.Getenv("VXTEST_BIN"), &r)
	default:
		err = fmt.Errorf("unknown stage %s", name)
	}
	r.Secs = time.Since(start).Seconds()
	return r, err
}
