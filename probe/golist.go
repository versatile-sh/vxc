package probe

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"time"

	"github.com/versatile-sh/go-versatile/port"
)

const loaderFields = "ImportPath,Name,Dir,GoFiles,CgoFiles,ImportMap,Imports,ForTest,DepOnly,Standard,Error,Module"

// Listed is one package as go list -json reports it, the subset a type-checking loader reads.
type Listed struct {
	ImportPath string
	Name       string
	Dir        string
	GoFiles    []string
	CgoFiles   []string
	ImportMap  map[string]string
	Imports    []string
	ForTest    string
	DepOnly    bool
	Standard   bool
	Error      *struct{ Err string }
	Module     *struct{ GoVersion string }
}

// Listing is the outcome of one go list run: the packages and what the run cost.
type Listing struct {
	Packages []*Listed
	Roots    int
	Bytes    int
	Elapsed  time.Duration
}

// ListOptions selects the go list flags: test variants, and only the fields a loader reads.
type ListOptions struct {
	Test       bool
	LoaderOnly bool
}

// GoList runs go list -deps -json for pattern in dir and decodes every package, timed with now.
func GoList(now port.Clock, dir, pattern string, o ListOptions) (Listing, error) {
	flags := "-json"
	if o.LoaderOnly {
		flags = "-json=" + loaderFields
	}
	args := []string{"list", "-e", "-deps", flags}
	if o.Test {
		args = append(args, "-test")
	}
	args = append(args, pattern)
	cmd := exec.CommandContext(context.Background(), "go", args...) //nolint:forbidigo // developer probe with no caller context
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	start := now()
	raw, err := cmd.Output()
	if err != nil {
		return Listing{}, fmt.Errorf("go list: %w: %s", err, stderr.String())
	}
	out := Listing{Bytes: len(raw)}
	dec := json.NewDecoder(bytes.NewReader(raw))
	for {
		var p Listed
		if err := dec.Decode(&p); err == io.EOF {
			break
		} else if err != nil {
			return Listing{}, err
		}
		out.Packages = append(out.Packages, &p)
		if !p.DepOnly {
			out.Roots++
		}
	}
	out.Elapsed = now().Sub(start)
	return out, nil
}
