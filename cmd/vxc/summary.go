package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	lintapp "github.com/versatile-sh/vxc/lint/app"
	lintmigrate "github.com/versatile-sh/vxc/lint/migrate"
)

var installedGolangci = lintapp.InstalledGolangci

// golangciProbe bounds the golangci-lint --version run: migrate only reads files, so a slow or hanging binary on the PATH
// leaves the installed version out instead of stalling the summary.
const golangciProbe = 3 * time.Second

// isTerminal reports whether w is a terminal; a variable so tests can take the terminal path.
var isTerminal = func(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	st, err := f.Stat()
	if err != nil || st.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	null, err := os.Stat(os.DevNull)
	return err != nil || !os.SameFile(st, null)
}

// summary prints the short report of vxc migrate; rel shows a path relative to the working directory and arg is the dir
// argument the next commands need ("" for the working directory).
func (c coverage) summary(ctx context.Context, w io.Writer, rel func(string) string, arg string, parts []part, written, piped bool) {
	var from, kinds []string
	golangci := false
	for _, p := range parts {
		kind := ""
		if p.lint != nil && len(p.lint.Sources) > 0 {
			kind = p.lint.Sources[0].Kind
		}
		if i := slices.Index(from, rel(p.from)); i < 0 {
			from, kinds = append(from, rel(p.from)), append(kinds, kind)
		} else if kinds[i] == "" {
			kinds[i] = kind
		}
		for _, a := range p.also {
			if !slices.Contains(from, rel(a)) {
				from, kinds = append(from, rel(a)), append(kinds, "")
			}
		}
		golangci = golangci || p.lint != nil || p.fmt != nil
	}
	for i, k := range kinds {
		if k != "" {
			from[i] += " (" + k + " config)"
		}
	}
	fmt.Fprintf(w, "vxc migrate · %s\n\n", strings.Join(from, ", "))
	if golangci {
		c.parity(ctx, w)
	}
	for _, p := range parts {
		switch {
		case p.lint != nil:
			fmt.Fprintf(w, "%-9s%s\n", "Lint", c.lintLine(p.lint))
		case p.fmt != nil:
			if m := p.fmt.Migrated(); len(m) > 0 {
				fmt.Fprintf(w, "%-9s%s carried\n", "Format", strings.Join(m, ", "))
			} else {
				fmt.Fprintf(w, "%-9s%s\n", "Format", "settings carried")
			}
		default:
			fmt.Fprintf(w, "%-9scopied from %s\n", titled(p.tool), rel(p.from))
		}
	}
	if golangci {
		if len(c.lost) == 0 {
			fmt.Fprintf(w, "%-9snothing\n", "Missing")
		} else {
			fmt.Fprintf(w, "%-9s%s: keep golangci-lint for these\n", "Missing", strings.Join(c.lost, ", "))
		}
	}
	fmt.Fprintln(w, "\nNext")
	var next [][2]string
	in := ""
	if arg != "" {
		in = "cd " + arg + " && "
		arg = " " + arg
	}
	if !written {
		next = append(next, [2]string{"vxc migrate -write" + arg, "write vxc.yml"})
	}
	if !written && !piped {
		next = append(next, [2]string{"vxc migrate" + arg + " | less", "read it first"})
	}
	next = append(next, [2]string{in + "vxc lint", "run it"})
	if len(c.moved) > 0 {
		next = append(next, [2]string{in + "vxc fmt -check", "check formatting in CI: vxc lint does not report unformatted files"})
	}
	width := 0
	for _, n := range next {
		width = max(width, len(n[0]))
	}
	for _, n := range next {
		fmt.Fprintf(w, "  %-*s   %s\n", width, n[0], n[1])
	}
}

func relTo(dir string) func(string) string {
	return func(p string) string {
		if r, err := filepath.Rel(dir, p); err == nil && !strings.HasPrefix(r, "..") {
			return r
		}
		return p
	}
}

func (c coverage) parity(ctx context.Context, w io.Writer) {
	fmt.Fprintf(w, "%-9svxc reports what golangci-lint %s reports.\n", "Parity", lintapp.PeerGolangci)
	ctx, cancel := context.WithTimeout(ctx, golangciProbe)
	defer cancel()
	switch v := installedGolangci(ctx); {
	case v == "":
	case lintapp.IsPeerGolangci(v):
		fmt.Fprintf(w, "%-9sInstalled: golangci-lint %s, the same.\n", "", v)
	default:
		fmt.Fprintf(w, "%-9sInstalled: golangci-lint %s, not %s. Its findings differ from %s's,\n%-9sso comparing vxc against it shows differences that are not vxc's.\n", "", v, lintapp.PeerGolangci, lintapp.PeerGolangci, "")
	}
}

func (c coverage) lintLine(r *lintmigrate.Result) string {
	var linters, settings, partial, unsupported int
	for _, it := range r.Items {
		if it.Status != lintmigrate.Migrated && c.onFmtSide(it.Linter) {
			continue
		}
		switch {
		case it.Status == lintmigrate.Partial:
			partial++
		case it.Status == lintmigrate.Unsupported:
			unsupported++
		case strings.Contains(it.Linter, "."):
			settings++
		default:
			linters++
		}
	}
	s := plural(linters, "linter")
	if settings > 0 {
		s += " and " + plural(settings, "setting")
	}
	s += " carried"
	if partial > 0 {
		s += fmt.Sprintf(", %d in part", partial)
	}
	if unsupported > 0 {
		s += fmt.Sprintf(", %d not carried", unsupported)
	}
	return s
}

func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

func titled(s string) string { return strings.ToUpper(s[:1]) + s[1:] }
