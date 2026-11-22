package conformance

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/tools/txtar"
)

// FmtPeers are the formatters vxfmt is compared with, each with the vxfmt flags that select the same formatting.
var FmtPeers = map[string][]string{
	"gofmt":     {"-config", ".conform-gofmt.yml"},
	"gofmt-s":   {"-no-config"},
	"gofumpt":   {"-no-config", "-enable", "gofumpt"},
	"goimports": {"-no-config", "-enable", "goimports"},
}

const plainGofmt = "enable: [gofmt]\nsettings:\n  gofmt:\n    simplify: false\n"

func goFiles(s *Scenario) []string {
	var out []string
	for _, f := range s.Files {
		if strings.HasSuffix(f.Name, ".go") {
			out = append(out, f.Name)
		}
	}
	return out
}

func formatted(ctx context.Context, dir string, env []string, s *Scenario, name string, args ...string) (Observation, map[string][]byte, error) {
	o := Observation{Class: Clean}
	outs := map[string][]byte{}
	for _, f := range goFiles(s) {
		r, err := command(ctx, dir, env, name, append(args, f)...)
		if err != nil {
			return o, nil, err
		}
		o.Reason += string(r.stderr)
		if r.exit != 0 {
			o.Class = Errored
			for _, l := range lines(r.stderr) {
				if location.MatchString(l) {
					o.Lines = append(o.Lines, "error: "+l)
				}
			}
			continue
		}
		outs[f] = r.stdout
		if o.Class == Clean && string(r.stdout) != string(input(s, f)) {
			o.Class = Findings
		}
		for i, l := range strings.Split(string(r.stdout), "\n") {
			o.Lines = append(o.Lines, fmt.Sprintf("%s:%04d %q", f, i+1, l))
		}
	}
	return o, outs, nil
}

func input(s *Scenario, name string) []byte {
	for _, f := range s.Files {
		if f.Name == name {
			return f.Data
		}
	}
	return nil
}

// Vxfmt is the vxfmt side: the binary at bin on each Go file of the scenario, with the flags of the one peer the
// scenario is compared with. Every output is formatted a second time and must not change: vxfmt is idempotent.
func Vxfmt(base []string, bin string) Side {
	return Side{
		Name:    "vxfmt",
		Version: func(context.Context) (string, error) { return "vxfmt (this checkout)", nil },
		Run: func(ctx context.Context, dir string, s *Scenario) (Observation, error) {
			args, ok := FmtPeers[s.Peers[0]]
			if len(s.Peers) != 1 || !ok {
				return Observation{}, fmt.Errorf("vxfmt runs against one formatter peer, got %v", s.Peers)
			}
			if err := os.WriteFile(filepath.Join(dir, ".conform-gofmt.yml"), []byte(plainGofmt), 0o600); err != nil {
				return Observation{}, err
			}
			env := append(Env(base, s), "VXFMT_CACHE="+filepath.Join(dir, ".conform-cache"), "XDG_CACHE_HOME="+filepath.Join(dir, ".conform-cache"))
			args = append([]string{"-no-cache"}, args...)
			o, outs, err := formatted(ctx, dir, env, s, bin, args...)
			if err != nil {
				return o, err
			}
			for f, out := range outs {
				if err := os.WriteFile(filepath.Join(dir, f), out, 0o600); err != nil {
					return o, err
				}
				r, err := command(ctx, dir, env, bin, append(args, f)...)
				if err != nil {
					return o, err
				}
				if r.exit != 0 || string(r.stdout) != string(out) {
					return o, fmt.Errorf("vxfmt is not idempotent on %s with %v", f, args)
				}
			}
			return o, nil
		},
	}
}

// Formatter is a formatter peer: name runs with args on each Go file; version must contain pin, or the peer is skipped.
func Formatter(base []string, peer, name, pin string, version func(ctx context.Context) (string, error), args ...string) Side {
	return Side{
		Name: peer,
		Version: func(ctx context.Context) (string, error) {
			v, err := version(ctx)
			if err == nil && !strings.Contains(v, pin) {
				return "", fmt.Errorf("%s is %q, the suite is pinned to %s", name, v, pin)
			}
			return v, err
		},
		Run: func(ctx context.Context, dir string, s *Scenario) (Observation, error) {
			o, _, err := formatted(ctx, dir, Env(base, s), s, name, args...)
			return o, err
		},
	}
}

func noFinalNewline(files []txtar.File, names []string) {
	for i, f := range files {
		for _, n := range names {
			if f.Name == n {
				files[i].Data = []byte(strings.TrimSuffix(string(f.Data), "\n"))
			}
		}
	}
}
