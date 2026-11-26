// Package lines is a prototype of golines' long-line shortening (golangci/golines v0.16.0, MIT, see NOTICE) on
// go/ast and the token stream instead of a decorated syntax tree: line breaks are inserted into the source, then gofmt.
package lines

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"sort"
	"strconv"
	"strings"

	gofmt "github.com/versatile-sh/vxc/fmt/internal/gofmt"
)

const (
	marker    = "//golines:shorten:"
	maxRounds = 20
)

// Config holds golines' settings that the prototype honours.
type Config struct {
	MaxLen         int
	TabLen         int
	ChainSplitDots bool
	ReformatTags   bool
	ShortenComment bool
}

// Default is golines' default configuration.
func Default() Config {
	return Config{MaxLen: 100, TabLen: 4, ChainSplitDots: true, ReformatTags: true}
}

// Process shortens the long lines of src as golines does, round after round, and returns gofmt's output.
func Process(src []byte, cfg Config) ([]byte, error) {
	content, err := formatSource(src)
	if err != nil {
		return nil, err
	}
	for round := 0; ; round++ {
		lines := strings.Split(string(content), "\n")
		annotated, n := annotate(lines, blockCommentLines(content), cfg)
		if n == 0 && (round > 0 || !cfg.ReformatTags || !hasMultipleTagEntries(lines)) || round > maxRounds {
			break
		}
		next, err := shorten([]byte(strings.Join(annotated, "\n")), cfg)
		if err != nil {
			return nil, err
		}
		content = next
	}
	content = strip(content)
	if cfg.ShortenComment {
		content = shortenComments(content, cfg)
	}
	return formatSource(content)
}

func lineLength(line string, tabLen int) int {
	n := 0
	for _, r := range line {
		if r == '\t' {
			n += tabLen
		} else {
			n++
		}
	}
	return n
}

func isMarker(line string) bool { return strings.HasPrefix(strings.Trim(line, " \t"), marker) }

func markerLen(line string) int {
	if !isMarker(line) {
		return -1
	}
	n, err := strconv.Atoi(strings.TrimPrefix(strings.Trim(line, " \t"), marker))
	if err != nil {
		return -1
	}
	return n
}

func isComment(line string) bool { return strings.HasPrefix(strings.Trim(line, " \t"), "//") }

func blockCommentLines(src []byte) map[int]bool {
	inside := map[int]bool{}
	fset := token.NewFileSet()
	tf := fset.AddFile("", -1, len(src))
	var sc scanner.Scanner
	sc.Init(tf, src, nil, scanner.ScanComments)
	for {
		pos, tok, lit := sc.Scan()
		if tok == token.EOF {
			return inside
		}
		if tok == token.COMMENT && strings.HasPrefix(lit, "/*") {
			for l := tf.Line(pos) + 1; l <= tf.Line(pos+token.Pos(len(lit))); l++ {
				inside[l-1] = true
			}
		}
	}
}

func annotate(lines []string, inComment map[int]bool, cfg Config) ([]string, int) {
	var out []string
	n := 0
	prev := -1
	for i, line := range lines {
		length := lineLength(line, cfg.TabLen)
		switch {
		case prev > -1 && length <= cfg.MaxLen:
			out = out[:len(out)-1]
		case prev > -1 && length < prev:
			out[len(out)-1] = marker + strconv.Itoa(length)
			n++
		case prev == -1 && !isComment(line) && !inComment[i] && length > cfg.MaxLen:
			out = append(out, marker+strconv.Itoa(length))
			n++
		}
		out = append(out, line)
		prev = markerLen(line)
	}
	return out, n
}

func strip(content []byte) []byte {
	var keep []string
	for _, l := range strings.Split(string(content), "\n") {
		if !isMarker(l) {
			keep = append(keep, l)
		}
	}
	return []byte(strings.Join(keep, "\n"))
}

type shortener struct {
	cfg     Config
	fset    *token.FileSet
	tf      *token.File
	src     []byte
	marked  map[ast.Node]bool
	tails   map[*ast.Field]bool
	argTail map[ast.Node]bool
	toks    []token.Pos
	kinds   []token.Token
	inserts map[int]string
	repls   map[int]repl
}

type repl struct {
	end  int
	text string
}

func shorten(src []byte, cfg Config) ([]byte, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	s := &shortener{cfg: cfg, fset: fset, tf: fset.File(f.FileStart), src: src, marked: map[ast.Node]bool{}, tails: map[*ast.Field]bool{}, argTail: map[ast.Node]bool{}, inserts: map[int]string{}, repls: map[int]repl{}}
	s.scan()
	s.mark(f)
	for _, d := range f.Decls {
		s.decl(d)
	}
	return formatSource(s.apply())
}

func (s *shortener) scan() {
	var sc scanner.Scanner
	sc.Init(s.tf, s.src, nil, scanner.ScanComments)
	for {
		pos, tok, _ := sc.Scan()
		if tok == token.EOF {
			return
		}
		if tok == token.COMMENT || tok == token.SEMICOLON && s.src[s.tf.Offset(pos)] != ';' {
			continue
		}
		s.toks = append(s.toks, pos)
		s.kinds = append(s.kinds, tok)
	}
}

func (s *shortener) mark(f *ast.File) {
	starts := map[int]bool{}
	for _, cg := range f.Comments {
		for _, c := range cg.List {
			if strings.HasPrefix(c.Text, marker) {
				line := s.tf.Line(c.Pos())
				if line < s.tf.LineCount() {
					if i := s.firstToken(s.tf.LineStart(line + 1)); i >= 0 && s.tf.Line(s.toks[i]) == line+1 {
						starts[s.tf.Offset(s.toks[i])] = true
					}
				}
			}
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		if n == nil {
			return false
		}
		if off := s.tf.Offset(n.Pos()); starts[off] {
			s.marked[n] = true
			delete(starts, off)
		}
		return true
	})
	for off := range starts {
		var inner *ast.Field
		ast.Inspect(f, func(n ast.Node) bool {
			if n == nil || s.tf.Offset(n.Pos()) > off || s.tf.Offset(n.End()) <= off {
				return false
			}
			if fl, ok := n.(*ast.Field); ok {
				inner = fl
			}
			return true
		})
		if inner != nil {
			s.tails[inner] = true
		}
	}
}

func (s *shortener) firstToken(p token.Pos) int {
	i := sort.Search(len(s.toks), func(i int) bool { return s.toks[i] >= p })
	if i == len(s.toks) {
		return -1
	}
	return i
}

func (s *shortener) has(n ast.Node) bool { return n != nil && s.marked[n] }

func (s *shortener) hasRecursive(n ast.Node) bool {
	if s.has(n) {
		return true
	}
	switch x := n.(type) {
	case *ast.FuncDecl:
		return x.Type != nil && x.Type.Params != nil && s.hasRecursive(x.Type.Params)
	case *ast.Field:
		return s.tails[x] || s.hasRecursive(x.Type)
	case *ast.SelectorExpr:
		return s.has(x.Sel) || s.has(x.X)
	case *ast.CallExpr:
		if s.hasRecursive(x.Fun) {
			return true
		}
		for _, a := range x.Args {
			if s.has(a) {
				return true
			}
		}
	case *ast.InterfaceType:
		return s.hasRecursive(x.Methods)
	case *ast.FieldList:
		for _, f := range x.List {
			if s.hasRecursive(f) {
				return true
			}
		}
	case *ast.CompositeLit:
		for _, e := range x.Elts {
			if s.hasRecursive(e) {
				return true
			}
		}
	}
	return false
}

func (s *shortener) before(n ast.Node) {
	off := s.tf.Offset(n.Pos())
	if !s.lineStartsAt(off) {
		s.breakAt(off)
		return
	}
	s.singleBreakBefore(off)
}

func (s *shortener) commentedStart(off int) int {
	for {
		lineStart := bytes.LastIndexByte(s.src[:off], '\n') + 1
		if strings.TrimSpace(string(s.src[lineStart:off])) != "" || lineStart == 0 {
			return off
		}
		prevStart := bytes.LastIndexByte(s.src[:lineStart-1], '\n') + 1
		prev := strings.TrimLeft(string(s.src[prevStart:lineStart-1]), " \t")
		if !strings.HasPrefix(prev, "//") {
			return off
		}
		off = prevStart + len(s.src[prevStart:lineStart-1]) - len(prev)
	}
}

func (s *shortener) singleBreakBefore(off int) {
	start := off
	for start > 0 && (s.src[start-1] == ' ' || s.src[start-1] == '\t' || s.src[start-1] == '\n') {
		start--
	}
	if bytes.Count(s.src[start:off], []byte("\n")) > 1 {
		s.repls[start] = repl{end: off, text: "\n"}
	}
}

func (s *shortener) lineStartsAt(off int) bool {
	i := off - 1
	for i >= 0 && (s.src[i] == ' ' || s.src[i] == '\t') {
		i--
	}
	return i < 0 || s.src[i] == '\n'
}

func (s *shortener) after(n ast.Node, list bool) {
	end := s.tf.Offset(n.End())
	i := s.firstToken(n.End())
	next := token.EOF
	if i >= 0 {
		next = s.kinds[i]
	}
	switch {
	case breaksAfter(next):
		if off := s.tf.Offset(s.toks[i]) + len(next.String()); !s.lineEndsAt(off) {
			s.breakAt(off)
		}
	case (list || s.argTail[n]) && (next == token.RPAREN || next == token.RBRACE):
		if past := s.pastBlockComments(end); !s.lineEndsAt(past) {
			if !strings.Contains(s.inserts[end], ",") {
				s.inserts[end] += ","
			}
			s.breakAt(past)
		}
	case !list && s.lineCommentAt(end):
		s.breakAt(end)
	}
}

func breaksAfter(k token.Token) bool {
	return k == token.COMMA || k == token.PERIOD || k.Precedence() > 0
}

func (s *shortener) breakAt(off int) {
	if !strings.HasSuffix(s.inserts[off], "\n") {
		s.inserts[off] += "\n"
	}
}

func (s *shortener) pastBlockComments(off int) int {
	for {
		o := off
		for o < len(s.src) && (s.src[o] == ' ' || s.src[o] == '\t') {
			o++
		}
		if !bytes.HasPrefix(s.src[o:], []byte("/*")) {
			return off
		}
		end := bytes.Index(s.src[o:], []byte("*/"))
		if end < 0 || bytes.IndexByte(s.src[o:o+end], '\n') >= 0 {
			return off
		}
		off = o + end + 2
	}
}

func (s *shortener) lineCommentAt(off int) bool {
	for off < len(s.src) && (s.src[off] == ' ' || s.src[off] == '\t') {
		off++
	}
	return bytes.HasPrefix(s.src[off:], []byte("//"))
}

func (s *shortener) lineEndsAt(off int) bool {
	for off < len(s.src) && (s.src[off] == ' ' || s.src[off] == '\t') {
		off++
	}
	return off >= len(s.src) || s.src[off] == '\n' || s.lineCommentAt(off)
}

func (s *shortener) replace(n ast.Node, text string) {
	s.repls[s.tf.Offset(n.Pos())] = repl{end: s.tf.Offset(n.End()), text: text}
}

func (s *shortener) apply() []byte {
	offs := make([]int, 0, len(s.inserts)+len(s.repls))
	for o := range s.inserts {
		offs = append(offs, o)
	}
	for o := range s.repls {
		if _, dup := s.inserts[o]; !dup {
			offs = append(offs, o)
		}
	}
	sort.Ints(offs)
	var out bytes.Buffer
	prev := 0
	for _, o := range offs {
		out.Write(s.src[prev:o])
		out.WriteString(s.inserts[o])
		prev = o
		if r, ok := s.repls[o]; ok {
			out.WriteString(r.text)
			prev = r.end
		}
	}
	out.Write(s.src[prev:])
	return out.Bytes()
}

func (s *shortener) list(n ast.Node, i int) {
	if i == 0 {
		s.before(n)
	} else {
		s.singleBreakBefore(s.commentedStart(s.tf.Offset(n.Pos())))
	}
	s.after(n, true)
}

func (s *shortener) decl(d ast.Decl) {
	switch x := d.(type) {
	case *ast.FuncDecl:
		if x.Type != nil && x.Type.Params != nil && s.hasRecursive(x) {
			s.fields(x.Type.Params)
		}
		if x.Body != nil {
			s.stmt(x.Body, false)
		}
	case *ast.GenDecl:
		force := s.has(x)
		for _, sp := range x.Specs {
			s.spec(sp, force)
		}
	}
}

func (s *shortener) fields(fl *ast.FieldList) {
	for i, f := range fl.List {
		s.list(f, i)
	}
}

func (s *shortener) spec(sp ast.Spec, force bool) {
	force = force || s.has(sp)
	switch x := sp.(type) {
	case *ast.ValueSpec:
		s.exprs(x.Values, force, false)
	case *ast.TypeSpec:
		s.expr(x.Type, false, false)
	}
}

func (s *shortener) stmts(list []ast.Stmt) {
	for _, st := range list {
		s.stmt(st, false)
	}
}

func (s *shortener) stmt(st ast.Stmt, force bool) {
	if st == nil {
		return
	}
	force = force || s.has(st)
	switch x := st.(type) {
	case *ast.AssignStmt:
		s.exprs(x.Rhs, force, false)
	case *ast.BlockStmt:
		if x != nil {
			s.stmts(x.List)
		}
	case *ast.CaseClause:
		if force {
			for i, a := range x.List {
				if i < len(x.List)-1 {
					s.after(a, false)
				}
				s.expr(a, false, false)
			}
		}
		s.stmts(x.Body)
	case *ast.CommClause:
		s.stmts(x.Body)
	case *ast.DeclStmt:
		s.decl(x.Decl)
	case *ast.DeferStmt:
		s.expr(x.Call, force, false)
	case *ast.ExprStmt:
		s.expr(x.X, force, false)
	case *ast.ForStmt:
		s.stmt(x.Body, false)
	case *ast.GoStmt:
		s.expr(x.Call, force, false)
	case *ast.IfStmt:
		s.expr(x.Cond, force, false)
		s.stmt(x.Body, false)
		if x.Init != nil {
			s.stmt(x.Init, force)
		}
		if x.Else != nil {
			s.stmt(x.Else, force)
		}
	case *ast.RangeStmt:
		s.stmt(x.Body, false)
	case *ast.ReturnStmt:
		s.exprs(x.Results, force, false)
	case *ast.SelectStmt:
		s.stmt(x.Body, false)
	case *ast.SwitchStmt:
		s.stmt(x.Body, false)
		if x.Tag != nil {
			s.expr(x.Tag, force, false)
		}
	case *ast.TypeSwitchStmt:
		s.stmt(x.Body, false)
	}
}

func (s *shortener) exprs(list []ast.Expr, force, chain bool) {
	for _, e := range list {
		s.expr(e, force, chain)
	}
}

func chainLength(c *ast.CallExpr) int {
	n := 1
	for {
		sel, ok := c.Fun.(*ast.SelectorExpr)
		if !ok {
			return n
		}
		if c, ok = sel.X.(*ast.CallExpr); !ok {
			return n
		}
		n++
	}
}

func (s *shortener) expr(e ast.Expr, force, chain bool) {
	if e == nil {
		return
	}
	force = force || s.has(e)
	switch x := e.(type) {
	case *ast.BinaryExpr:
		if (x.Op == token.LAND || x.Op == token.LOR) && force {
			if s.lineStartsAt(s.tf.Offset(x.Y.Pos())) {
				s.expr(x.X, force, chain)
			} else {
				s.before(x.Y)
			}
		} else {
			s.expr(x.X, force, chain)
			s.expr(x.Y, force, chain)
		}
	case *ast.CallExpr:
		if n := len(x.Args); n > 0 {
			s.argTail[x.Args[n-1]] = true
		}
		args := force || s.hasRecursive(x)
		if _, ok := x.Fun.(*ast.SelectorExpr); ok && args && s.cfg.ChainSplitDots && (chain || chainLength(x) > 1) {
			s.after(x, false)
			if n := len(x.Args); n > 0 && s.tf.Line(x.Args[0].Pos()) > s.tf.Line(x.Lparen) {
				s.after(x.Args[n-1], true)
			}
			s.exprs(x.Args, false, true)
			s.expr(x.Fun, force, true)
			return
		}
		for i, a := range x.Args {
			if args {
				s.list(a, i)
			}
			s.expr(a, false, chain)
		}
		s.expr(x.Fun, force, chain)
	case *ast.CompositeLit:
		if force || s.hasRecursive(x) {
			for i, el := range x.Elts {
				if i == 0 {
					s.before(el)
				}
				s.after(el, true)
			}
		}
		s.exprs(x.Elts, false, chain)
	case *ast.FuncLit:
		s.stmt(x.Body, false)
	case *ast.FuncType:
		if force && x.Params != nil {
			s.fields(x.Params)
		}
	case *ast.InterfaceType:
		for _, m := range x.Methods.List {
			if s.has(m) {
				s.expr(m.Type, true, chain)
			}
		}
	case *ast.StructType:
		if s.cfg.ReformatTags {
			s.tags(x.Fields)
		}
	case *ast.KeyValueExpr:
		s.expr(x.Value, force, chain)
	case *ast.SelectorExpr:
		s.expr(x.X, force, chain)
	case *ast.UnaryExpr:
		s.expr(x.X, force, chain)
	}
}

// Untouched reports whether Process leaves src, a gofmt-formatted file, as it is without needing a round: no line to
// shorten, no struct tags to align, no comment to wrap.
func Untouched(src []byte, cfg Config) bool {
	lines := strings.Split(string(src), "\n")
	if _, n := annotate(lines, blockCommentLines(src), cfg); n > 0 || cfg.ReformatTags && hasMultipleTagEntries(lines) {
		return false
	}
	if !cfg.ShortenComment {
		return true
	}
	for _, l := range lines {
		if isComment(l) && !directive().MatchString(l) && lineLength(l, cfg.TabLen) > cfg.MaxLen {
			return false
		}
	}
	return true
}

func formatSource(src []byte) ([]byte, error) {
	return gofmt.Source("", src, gofmt.Options{}, true)
}
