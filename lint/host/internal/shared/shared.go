// Package shared holds what the hosted linters of lint/host and its subpackages have in common.
package shared

import (
	"go/token"
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// Warnings receives the warnings that a hosted linter's settings raise where golangci-lint logs a warning and goes on.
var Warnings io.Writer = os.Stderr

// Workdir is the directory a hosted linter names the other copy of a duplicate relative to, as golangci-lint does; empty means the process working directory.
var Workdir string

// RelativeToWorkdir returns name relative to Workdir, or to the process working directory when Workdir is empty.
func RelativeToWorkdir(name string) string {
	wd := Workdir
	if wd == "" {
		var err error
		if wd, err = os.Getwd(); err != nil {
			return name
		}
	}
	if rel, err := filepath.Rel(wd, name); err == nil {
		return rel
	}
	return name
}

// Files maps each file name of the pass to its token.File.
func Files(pass *analysis.Pass) map[string]*token.File {
	files := map[string]*token.File{}
	for _, f := range pass.Files {
		tf := pass.Fset.File(f.Pos())
		files[tf.Name()] = tf
	}
	return files
}

// Or returns *b, or def when b is nil.
func Or(b *bool, def bool) bool {
	if b == nil {
		return def
	}
	return *b
}

// Source is a file of a pass under the name its findings are reported at, which for a cgo package is the original .go file.
type Source struct {
	// Name is the position-adjusted file name.
	Name  string
	File  *token.File
	lines map[int]token.Pos
}

// Pos returns the position of a line and column of the original file, in the compiled file that stands for it.
func (s *Source) Pos(line, col int) token.Pos {
	var pos token.Pos
	if s.lines != nil {
		p, ok := s.lines[line]
		if !ok {
			return token.NoPos
		}
		pos = p
	} else {
		if line < 1 || line > s.File.LineCount() {
			return token.NoPos
		}
		pos = s.File.LineStart(line)
	}
	if col > 1 {
		pos += token.Pos(col - 1)
	}
	return pos
}

// Sources maps each original file name of the pass to its Source, following //line directives as cgo writes them and leaving out the files cgo generates.
func Sources(pass *analysis.Pass) map[string]*Source {
	out := map[string]*Source{}
	for _, f := range pass.Files {
		tf := pass.Fset.File(f.Pos())
		if tf.LineCount() == 0 {
			continue
		}
		if !redirected(tf) {
			if !generatedByCgo(tf.Name()) {
				out[tf.Name()] = &Source{Name: tf.Name(), File: tf}
			}
			continue
		}
		for i := 1; i <= tf.LineCount(); i++ {
			p := tf.PositionFor(tf.LineStart(i), true)
			if p.Filename == tf.Name() || !strings.HasSuffix(p.Filename, ".go") || generatedByCgo(p.Filename) {
				continue
			}
			s := out[p.Filename]
			if s == nil {
				s = &Source{Name: p.Filename, File: tf, lines: map[int]token.Pos{}}
				out[p.Filename] = s
			}
			if s.lines == nil {
				continue
			}
			if _, seen := s.lines[p.Line]; !seen {
				s.lines[p.Line] = tf.LineStart(i)
			}
		}
	}
	return out
}

func redirected(tf *token.File) bool {
	for _, line := range []int{min(2, tf.LineCount()), tf.LineCount()} {
		if tf.PositionFor(tf.LineStart(line), true).Filename != tf.Name() {
			return true
		}
	}
	return false
}

func generatedByCgo(name string) bool { return strings.HasPrefix(filepath.Base(name), "_cgo_") }
