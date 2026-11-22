package corpus

import (
	"bytes"
	"context"
	"fmt"
	"go/scanner"
	"go/token"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"golang.org/x/tools/txtar"

	"github.com/versatile-sh/vxc/bench/conformance"
)

type mutator struct {
	name string
	fn   func(rng *rand.Rand, src []byte) []byte
}

func tokenOffsets(src []byte) (starts, ends []int) {
	fset := token.NewFileSet()
	f := fset.AddFile("x.go", -1, len(src))
	var s scanner.Scanner
	s.Init(f, src, func(token.Position, string) {}, scanner.ScanComments)
	for {
		pos, tok, lit := s.Scan()
		if tok == token.EOF {
			return
		}
		off := f.Offset(pos)
		n := len(lit)
		if n == 0 {
			n = len(tok.String())
		}
		starts, ends = append(starts, off), append(ends, min(off+n, len(src)))
	}
}

func splice(src []byte, at, del int, ins string) []byte {
	out := append([]byte{}, src[:at]...)
	out = append(out, ins...)
	return append(out, src[at+del:]...)
}

var mutators = []mutator{
	{"delete-token", func(r *rand.Rand, src []byte) []byte {
		s, e := tokenOffsets(src)
		if len(s) == 0 {
			return src
		}
		i := r.IntN(len(s))
		return splice(src, s[i], e[i]-s[i], "")
	}},
	{"duplicate-token", func(r *rand.Rand, src []byte) []byte {
		s, e := tokenOffsets(src)
		if len(s) == 0 {
			return src
		}
		i := r.IntN(len(s))
		return splice(src, e[i], 0, " "+string(src[s[i]:e[i]]))
	}},
	{"swap-lines", func(r *rand.Rand, src []byte) []byte {
		lines := bytes.SplitAfter(src, []byte("\n"))
		if len(lines) < 2 {
			return src
		}
		i := r.IntN(len(lines) - 1)
		lines[i], lines[i+1] = lines[i+1], lines[i]
		return bytes.Join(lines, nil)
	}},
	{"inject-comment", func(r *rand.Rand, src []byte) []byte {
		s, e := tokenOffsets(src)
		if len(s) == 0 {
			return src
		}
		i := r.IntN(len(s))
		c := []string{"/* c */", "//c\n", "/*\n*/", "// nolint\n", "//go:generate x\n"}[r.IntN(5)]
		if r.IntN(2) == 0 {
			return splice(src, s[i], 0, c)
		}
		return splice(src, e[i], 0, c)
	}},
	{"crlf", func(r *rand.Rand, src []byte) []byte {
		if r.IntN(2) == 0 {
			return bytes.ReplaceAll(src, []byte("\n"), []byte("\r\n"))
		}
		lines := bytes.SplitAfter(src, []byte("\n"))
		for i, l := range lines {
			if r.IntN(3) == 0 && bytes.HasSuffix(l, []byte("\n")) {
				lines[i] = append(l[:len(l)-1:len(l)-1], "\r\n"...)
			}
		}
		return bytes.Join(lines, nil)
	}},
	{"bom", func(r *rand.Rand, src []byte) []byte {
		if r.IntN(3) == 0 && len(src) > 0 {
			return splice(src, r.IntN(len(src)), 0, "\xef\xbb\xbf")
		}
		return append([]byte("\xef\xbb\xbf"), src...)
	}},
	{"long-line", func(r *rand.Rand, src []byte) []byte {
		lines := bytes.SplitAfter(src, []byte("\n"))
		i := r.IntN(len(lines))
		pad := strings.Repeat("x", 200+r.IntN(5000))
		lines[i] = append([]byte("// "+pad+"\n"), lines[i]...)
		return bytes.Join(lines, nil)
	}},
	{"truncate", func(r *rand.Rand, src []byte) []byte {
		if len(src) == 0 {
			return src
		}
		return src[:r.IntN(len(src))]
	}},
	{"odd-byte", func(r *rand.Rand, src []byte) []byte {
		if len(src) == 0 {
			return src
		}
		odd := []string{"\x00", "\xff", "\f", "\v", " ", " ", "\xc3"}
		return splice(src, r.IntN(len(src)), 0, odd[r.IntN(len(odd))])
	}},
	{"trailing-space", func(r *rand.Rand, src []byte) []byte {
		lines := bytes.SplitAfter(src, []byte("\n"))
		for i, l := range lines {
			if r.IntN(4) == 0 && bytes.HasSuffix(l, []byte("\n")) {
				lines[i] = append(l[:len(l)-1:len(l)-1], " \t\n"...)
			}
		}
		return bytes.Join(lines, nil)
	}},
}

func mutate(r *rand.Rand, src []byte) ([]byte, string) {
	var names []string
	for range 1 + r.IntN(2) {
		m := mutators[r.IntN(len(mutators))]
		src = m.fn(r, src)
		names = append(names, m.name)
	}
	return src, strings.Join(names, "+")
}

func seedFiles(dir string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() && strings.HasSuffix(p, ".go") {
			out = append(out, p)
		}
		return nil
	})
	slices.Sort(out)
	return out, err
}

func saveRepro(dir, name string, src []byte) {
	_ = os.MkdirAll(dir, 0o755)
	_ = os.WriteFile(filepath.Join(dir, name), src, 0o644)
}

// FuzzParser mutates seed files for limit and compares vxc_parser with go/parser on each mutant.
func FuzzParser(ctx context.Context, seeds, repros string, limit time.Duration, r *Result) error {
	files, err := seedFiles(seeds)
	if err != nil || len(files) == 0 {
		return fmt.Errorf("no seeds in %s: %v", seeds, err)
	}
	rng := rand.New(rand.NewPCG(1, 2))
	vxc, peer := conformance.VxcParser(), conformance.GoParser()
	end := time.Now().Add(limit)
	for time.Now().Before(end) {
		seed, err := os.ReadFile(files[rng.IntN(len(files))])
		if err != nil {
			continue
		}
		src, how := mutate(rng, seed)
		s := &conformance.Scenario{Files: []txtar.File{{Name: "f.go", Data: src}}}
		a, aerr := observeSafe(ctx, vxc, "", s)
		b, berr := observeSafe(ctx, peer, "", s)
		r.Files++
		switch {
		case aerr != nil || berr != nil:
			r.Crashes++
			r.Diffs = appendCapped(r.Diffs, fmt.Sprintf("%s: %v %v", how, aerr, berr))
			saveRepro(repros, fmt.Sprintf("parser-crash-%d.go", r.Files), src)
		case a.Class != b.Class || !slices.Equal(a.Lines, b.Lines):
			r.Divergent++
			r.Diffs = appendCapped(r.Diffs, fmt.Sprintf("%s: class vxc %s, peer %s: %s", how, a.Class, b.Class, firstDiff(a.Lines, b.Lines)))
			saveRepro(repros, fmt.Sprintf("parser-diff-%d.go", r.Files), src)
		default:
			r.Equal++
		}
	}
	return nil
}

// FuzzFmt mutates seed files for limit and compares vxfmt with one formatter peer on each mutant.
func FuzzFmt(ctx context.Context, seeds, repros, vxfmt, peerName string, limit time.Duration, r *Result) error {
	files, err := seedFiles(seeds)
	if err != nil || len(files) == 0 {
		return fmt.Errorf("no seeds in %s: %v", seeds, err)
	}
	base := os.Environ()
	var peer conformance.Side
	switch peerName {
	case "gofmt":
		peer = conformance.Formatter(base, "gofmt", "gofmt", conformance.Pinned("go"))
	case "gofmt-s":
		peer = conformance.Formatter(base, "gofmt-s", "gofmt", conformance.Pinned("go"), "-s")
	case "gofumpt":
		peer = conformance.Formatter(base, "gofumpt", "gofumpt", conformance.Pinned("gofumpt"))
	case "goimports":
		peer = conformance.Formatter(base, "goimports", "goimports", conformance.Pinned("goimports"))
	default:
		return fmt.Errorf("unknown peer %s", peerName)
	}
	if _, err := peer.Version(ctx); err != nil {
		return err
	}
	self := conformance.Vxfmt(base, vxfmt)
	rng := rand.New(rand.NewPCG(3, 4))
	end := time.Now().Add(limit)
	work, err := os.MkdirTemp("", "vxcorpus-fuzz-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	for time.Now().Before(end) {
		seed, err := os.ReadFile(files[rng.IntN(len(files))])
		if err != nil || len(seed) > 200<<10 {
			continue
		}
		src, how := mutate(rng, seed)
		s := &conformance.Scenario{Peers: []string{peerName}, Files: []txtar.File{{Name: "f.go", Data: src}}}
		r.Files++
		var obs [2]conformance.Observation
		var errs [2]error
		for i, side := range []conformance.Side{self, peer} {
			dir := filepath.Join(work, fmt.Sprint(i))
			_ = os.RemoveAll(dir)
			if err := s.Materialise(dir); err != nil {
				return err
			}
			obs[i], errs[i] = observeSafe(ctx, side, dir, s)
		}
		switch {
		case errs[0] != nil || errs[1] != nil:
			r.Crashes++
			r.Diffs = appendCapped(r.Diffs, fmt.Sprintf("%s: vxfmt: %v; %s: %v", how, errs[0], peerName, errs[1]))
			saveRepro(repros, fmt.Sprintf("fmt-%s-crash-%d.go", peerName, r.Files), src)
		case obs[0].Class != obs[1].Class || !slices.Equal(obs[0].Lines, obs[1].Lines):
			r.Divergent++
			r.Diffs = appendCapped(r.Diffs, fmt.Sprintf("%s: class vxfmt %s, %s %s: %s", how, obs[0].Class, peerName, obs[1].Class, firstDiff(obs[0].Lines, obs[1].Lines)))
			saveRepro(repros, fmt.Sprintf("fmt-%s-diff-%d.go", peerName, r.Files), src)
		default:
			r.Equal++
		}
	}
	return nil
}
