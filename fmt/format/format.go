// Package format runs the enabled formatters on one file: a single parse and print when the file is already in the
// form every formatter would leave, else each formatter in turn, in golangci-lint's order, exactly as the tool does.
package format

import (
	"bytes"
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"

	gci "github.com/daixiang0/gci/pkg/gci"
	gciconfig "github.com/daixiang0/gci/pkg/config"
	gofumpt "mvdan.cc/gofumpt/format"

	"github.com/versatile-sh/vxc/fmt/gomod"
	"github.com/versatile-sh/vxc/fmt/internal/gofmt"
	"github.com/versatile-sh/vxc/fmt/internal/goimports"
)

// GoFmt configures the gofmt pass: -s and the -r rules.
type GoFmt struct {
	Simplify bool
	Rules    []gofmt.Rule
}

// GoFumpt configures gofumpt; an empty LangVersion or ModulePath is read from the file's go.mod, as gofumpt does.
type GoFumpt struct {
	LangVersion string
	ModulePath  string
	Extra       gofumpt.Extra
}

// GoImports configures goimports: the comma-separated local prefixes of -local, and -format-only.
type GoImports struct {
	LocalPrefix string
	FormatOnly  bool
}

// Pipeline is the set of enabled formatters with their settings and the project they read; nil means disabled.
type Pipeline struct {
	GoFmt     *GoFmt
	GoFumpt   *GoFumpt
	GoImports *GoImports
	Gci       *gciconfig.Config
	Project   *gomod.Project
	Source    goimports.Source
}

// Result is the formatted output of one file with what it depended on, for the cache.
type Result struct {
	Out     []byte
	Changed bool
	Local   bool
	Fast    bool
	ModHash string
}

var rxGenerated = regexp.MustCompile(`^// Code generated .* DO NOT EDIT\.$`)

func isGenerated(f *ast.File) bool {
	for _, cg := range f.Comments {
		if cg.Pos() > f.Package {
			return false
		}
		for _, c := range cg.List {
			if rxGenerated.MatchString(c.Text) {
				return true
			}
		}
	}
	return false
}

// File formats src, the content of filename; explicit marks a file named on the command line or standard input, which
// gofumpt formats even when it is generated, and fragment accepts a program fragment as gofmt does on standard input.
func (p *Pipeline) File(ctx context.Context, filename string, src []byte, explicit, fragment bool) (res Result, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%s: formatter panic: %v", filename, r)
		}
	}()
	gm := p.Project.ModFor(dirOf(filename))
	if gm != nil {
		res.ModHash = gm.Hash
	}
	if !fragment && (p.GoFmt == nil || len(p.GoFmt.Rules) == 0) {
		ok, local, err := p.fast(ctx, filename, src, explicit, gm)
		if err != nil {
			return res, err
		}
		if ok {
			res.Out, res.Local, res.Fast = src, local, true
			return res, nil
		}
	}
	out, err := p.chain(ctx, filename, src, explicit, fragment, gm)
	if err != nil {
		return res, err
	}
	res.Out, res.Changed = out, !bytes.Equal(out, src)
	return res, nil
}

func (p *Pipeline) fast(ctx context.Context, filename string, src []byte, explicit bool, gm *gomod.GoMod) (clean, local bool, err error) {
	fset := token.NewFileSet()
	mode := parser.ParseComments
	if p.GoImports == nil {
		mode |= parser.SkipObjectResolution
	}
	f, err := parser.ParseFile(fset, filename, src, mode)
	if err != nil {
		return false, false, nil
	}
	local = true
	tf := fset.File(f.FileStart)
	if p.Gci != nil {
		raw, err := gciRaw(tf, f, src, p.Gci)
		if err != nil || !bytes.Equal(raw, src) {
			return false, false, nil
		}
	}
	if p.GoImports != nil && p.GoImports.FormatOnly {
		if !goimports.LayoutClean(fset, f, p.GoImports.LocalPrefix) {
			return false, false, nil
		}
	} else if p.GoImports != nil {
		ok, self, err := goimports.Clean(ctx, fset, f, filename, p.GoImports.LocalPrefix, p.Source, p.Project.Env.GOROOT)
		if err != nil || !ok {
			return false, false, nil
		}
		local = self
	}
	ast.SortImports(fset, f)
	switch {
	case p.GoFumpt != nil && (explicit || !isGenerated(f)):
		gofumpt.File(fset, f, p.fumptOptions(gm))
	case p.GoFmt != nil && p.GoFmt.Simplify:
		gofmt.Simplify(f)
	}
	var buf bytes.Buffer
	buf.Grow(len(src))
	if err := gofmt.Config.Fprint(&buf, fset, f); err != nil {
		return false, false, err
	}
	return bytes.Equal(buf.Bytes(), src), local, nil
}

func (p *Pipeline) fumptOptions(gm *gomod.GoMod) gofumpt.Options {
	o := gofumpt.Options{LangVersion: p.GoFumpt.LangVersion, ModulePath: p.GoFumpt.ModulePath, Extra: p.GoFumpt.Extra}
	if gm != nil {
		if o.LangVersion == "" {
			o.LangVersion = gm.Lang
		}
		if o.ModulePath == "" {
			o.ModulePath = gm.Path
		}
	}
	return o
}

func (p *Pipeline) chain(ctx context.Context, filename string, src []byte, explicit, fragment bool, gm *gomod.GoMod) ([]byte, error) {
	data := src
	var err error
	if p.GoFmt != nil {
		if data, err = gofmt.Source(filename, data, gofmt.Options{Simplify: p.GoFmt.Simplify, Rules: p.GoFmt.Rules}, fragment); err != nil {
			return nil, err
		}
	}
	if p.GoFumpt != nil {
		opts := p.fumptOptions(gm)
		data, err = gofmt.Apply(filename, data, fragment, func(fset *token.FileSet, f *ast.File) {
			if explicit || !isGenerated(f) {
				gofumpt.File(fset, f, opts)
			}
		})
		if err != nil {
			return nil, err
		}
	}
	if p.GoImports != nil {
		opt := &goimports.Options{LocalPrefix: p.GoImports.LocalPrefix, FormatOnly: p.GoImports.FormatOnly, Fragment: true, Comments: true, TabIndent: true, TabWidth: 8}
		if data, err = goimports.Process(ctx, filename, data, opt, p.Source, p.Project.Env.GOROOT); err != nil {
			return nil, err
		}
	}
	if p.Gci != nil {
		if _, data, err = gci.LoadFormat(data, filename, *p.Gci); err != nil {
			return nil, err
		}
	}
	return data, nil
}

func dirOf(filename string) string {
	abs, err := filepath.Abs(filename)
	if err != nil {
		return filepath.Dir(filename)
	}
	return filepath.Dir(abs)
}
