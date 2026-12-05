package directive

import (
	"cmp"
	"go/ast"
	"go/token"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/exhaustructv5/internal/astutil"
	"github.com/versatile-sh/vxc/lint/typed/native/exhaustructv5/internal/cache"
)

// Scanner reads and caches the directives of each file.
type Scanner struct {
	parser *astutil.FileParser
	cache  *cache.Cache[string, fileDirectives]

	diags *cache.Cache[string, []fileDiagnostic]
}

type fileDiagnostic struct {
	offset  int
	message string
}

const cachePreallocSize = 64

// NewScanner returns a scanner fed by the files parser reads.
func NewScanner(parser *astutil.FileParser) *Scanner {
	s := &Scanner{
		parser: parser,
		cache:  cache.New[string, fileDirectives](cachePreallocSize),
		diags:  cache.New[string, []fileDiagnostic](cachePreallocSize),
	}

	parser.OnFileParsed(s.onFileParsed)

	return s
}

func (s *Scanner) onFileParsed(fset *token.FileSet, file *ast.File) []analysis.Diagnostic {
	filename := astutil.PhysicalFilename(fset, file.Pos())

	fd, diags := s.parseFileDirectives(fset, file)

	s.cache.Set(filename, fd)
	s.diags.Set(filename, offsetDiagnostics(fset, diags))

	return diags
}

func offsetDiagnostics(fset *token.FileSet, diags []analysis.Diagnostic) []fileDiagnostic {
	held := make([]fileDiagnostic, 0, len(diags))

	for _, d := range diags {
		f := fset.File(d.Pos)
		if f == nil {
			continue
		}

		held = append(held, fileDiagnostic{offset: f.Offset(d.Pos), message: d.Message})
	}

	return held
}

// ProcessFiles scans files and returns their own directive diagnostics.
func (s *Scanner) ProcessFiles(fset *token.FileSet, files ...*ast.File) []analysis.Diagnostic {
	s.parser.ProcessFiles(fset, files...)

	var diags []analysis.Diagnostic

	for _, file := range files {
		held, ok := s.diags.Peek(astutil.PhysicalFilename(fset, file.Pos()))
		if !ok {
			continue
		}

		f := fset.File(file.Pos())
		if f == nil {
			continue
		}

		for _, d := range held {
			if d.offset < 0 || d.offset > f.Size() {
				continue
			}

			diags = append(diags, analysis.Diagnostic{
				Pos:     f.Pos(d.offset),
				Message: d.message,
			})
		}
	}

	return diags
}

// LookupPos returns the directives written at the physical line of pos.
func (s *Scanner) LookupPos(fset *token.FileSet, pos token.Pos) Directives {
	return s.Lookup(fset, astutil.PhysicalPosition(fset, pos))
}

// Lookup returns the directives at an unadjusted position, reading its file on a miss.
func (s *Scanner) Lookup(fset *token.FileSet, pos token.Position) Directives {
	if pos.Filename == "" {
		return nil
	}

	if fd, ok := s.cache.Get(pos.Filename); ok {
		return fd[pos.Line]
	}

	s.parser.ProcessFilename(fset, pos.Filename)

	if fd, ok := s.cache.Peek(pos.Filename); ok {
		return fd[pos.Line]
	}

	return nil
}

type fileDirectives map[int]Directives

func (*Scanner) parseFileDirectives(fset *token.FileSet, file *ast.File) (fileDirectives, []analysis.Diagnostic) {
	directives, diagnostics := parseCommentDirectives(fset, file.Comments)

	if len(directives) == 0 {
		return nil, diagnostics
	}

	retargetInline(directives, codeLines(fset, file, commentLines(directives)))

	result, conflicts := reduceByTarget(directives)

	return result, append(diagnostics, conflicts...)
}

func commentLines(directives map[int][]parsedDirective) map[int]bool {
	lines := make(map[int]bool, len(directives))

	for _, ds := range directives {
		for _, d := range ds {
			for _, line := range d.sharableLines() {
				lines[line] = true
			}
		}
	}

	return lines
}

func codeLines(fset *token.FileSet, file *ast.File, asked map[int]bool) map[int]int {
	lines := make(map[int]int, len(asked))

	ast.Inspect(file, func(n ast.Node) bool {
		switch n.(type) {
		case nil, *ast.Comment, *ast.CommentGroup:
			return false
		}

		start := astutil.PhysicalLine(fset, n.Pos())

		if end := astutil.PhysicalLine(fset, n.End()); end != start && asked[end] {
			if target, taken := lines[end]; !taken || start > target {
				lines[end] = start
			}
		}

		if asked[start] {
			lines[start] = start
		}

		return true
	})

	return lines
}

func retargetInline(directives map[int][]parsedDirective, codeLines map[int]int) {
	for _, ds := range directives {
		for i := range ds {
			if line, ok := ds[i].codeLine(codeLines); ok {
				ds[i].targetLine = line
			}
		}
	}
}

func reduceByTarget(directives map[int][]parsedDirective) (fileDirectives, []analysis.Diagnostic) {
	byTarget := make(map[int][]parsedDirective, len(directives))

	for _, ds := range directives {
		for _, d := range ds {
			byTarget[d.targetLine] = append(byTarget[d.targetLine], d)
		}
	}

	var diagnostics []analysis.Diagnostic

	result := make(fileDirectives, len(byTarget))

	for target, ds := range byTarget {
		slices.SortFunc(ds, func(a, b parsedDirective) int {
			return cmp.Compare(a.pos, b.pos)
		})

		result[target] = ds[0].directives

		for _, d := range ds[1:] {
			diagnostics = append(diagnostics, analysis.Diagnostic{
				Pos:     d.pos,
				Message: "directive ignored, conflicting directive already exists for the same target line",
			})
		}
	}

	return result, diagnostics
}

type parsedDirective struct {
	pos token.Pos

	line       int
	endLine    int
	targetLine int
	directives Directives
}

func (d parsedDirective) codeLine(codeLines map[int]int) (int, bool) {
	for _, line := range d.sharableLines() {
		if target, ok := codeLines[line]; ok {
			return target, true
		}
	}

	return 0, false
}

func (d parsedDirective) sharableLines() [2]int {
	return [2]int{d.line, d.endLine}
}

func parseCommentDirectives(
	fset *token.FileSet,
	comments []*ast.CommentGroup,
) (map[int][]parsedDirective, []analysis.Diagnostic) {
	var (
		directives  = make(map[int][]parsedDirective)
		diagnostics []analysis.Diagnostic
	)

	for _, cg := range comments {
		hasDirective := false

		for _, comment := range cg.List {
			found, parsed, errs := Parse(comment.Text)
			if !found {
				continue
			}

			pos := comment.Pos()

			for _, err := range errs {
				diagnostics = append(diagnostics, analysis.Diagnostic{
					Pos:     pos,
					Message: err.Error(),
				})
			}

			if len(parsed) == 0 {
				continue
			}

			if hasDirective {
				diagnostics = append(diagnostics, analysis.Diagnostic{
					Pos:     pos,
					Message: "multiple exhaustruct directives in a single comment group, ignoring",
				})

				continue
			}

			hasDirective = true

			line := astutil.PhysicalLine(fset, pos)

			directives[line] = append(directives[line], parsedDirective{
				pos:     pos,
				line:    line,
				endLine: astutil.PhysicalLine(fset, comment.End()),

				targetLine: astutil.PhysicalLine(fset, cg.End()) + 1,
				directives: parsed,
			})
		}
	}

	return directives, diagnostics
}
