package format

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	goversion "go/version"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	gofumpt "mvdan.cc/gofumpt/format"

	"github.com/versatile-sh/vxc/fmt/internal/printer"
	vx "github.com/versatile-sh/vxc/parser/ast"
	"github.com/versatile-sh/vxc/parser/scan"
	"github.com/versatile-sh/vxc/parser/syntax"
)

var (
	rxCommentDirective = sync.OnceValue(func() *regexp.Regexp {
		return regexp.MustCompile(`^(?:[a-z0-9-]+:[a-z0-9]|export |extern |line |no(?:inspection|lint)\b|#nosec\b|NOSONAR\b|sys(?:nb)?\b)`)
	})
	rxShebangComment = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`^//[^ /].*\bbin/`) })
)

// Verdict is what a proof on the node store established about a file: nothing, that it is clean, or that it changes.
type Verdict uint8

// The verdicts of Checker.Fumpt.
const (
	VerdictUnknown Verdict = iota
	VerdictClean
	VerdictDirty
)

// FumptClean reports whether gofumpt with o, after gofmt with -s when simplify is set, leaves src as it is, proved on
// vxc_parser's node store; explicit formats a generated file too, as gofumpt does. False means unknown, not unformatted.
func (c *Checker) FumptClean(src []byte, o gofumpt.Options, explicit, simplify bool) bool {
	return c.Fumpt(src, o, explicit, simplify) == VerdictClean
}

// Fumpt proves on the node store that gofumpt with o, after gofmt with -s when simplify is set, leaves src as it is
// (VerdictClean) or certainly changes it (VerdictDirty); explicit formats a generated file too, as gofumpt does.
func (c *Checker) Fumpt(src []byte, o gofumpt.Options, explicit, simplify bool) Verdict {
	if c == nil {
		c = new(Checker)
	}
	lang, ok := c.fumptLang(o)
	if !ok {
		return VerdictUnknown
	}
	defer c.release(src)
	c.parser.Bodies = syntax.All
	f, err := c.parser.Parse(src)
	if err != nil || f == nil {
		return VerdictUnknown
	}
	return c.fumptFile(f, src, o, lang, explicit, simplify)
}

func (c *Checker) fumptLang(o gofumpt.Options) (string, bool) {
	if rest := (gofumpt.Options{LangVersion: o.LangVersion, ModulePath: o.ModulePath, Extra: o.Extra}); o != rest || c.SplitLongLines {
		return "", false
	}
	lang := "go1"
	if o.LangVersion != "" {
		if lang = goversion.Lang(o.LangVersion); lang == "" {
			return "", false
		}
	}
	return lang, true
}

func (c *Checker) fumptFile(f *vx.File, src []byte, o gofumpt.Options, lang string, explicit, simplify bool) Verdict {
	if !explicit && generated(f) {
		if importsSorted(f) && (!simplify || !simplifiable(f)) && c.printsAs(f, src) {
			c.rememberClean(src)
			return VerdictClean
		}
		return VerdictUnknown
	}
	tidy := importsSorted(f) && !simplifiable(f)
	c.fumpt = newFumptCheck(f, o, lang)
	if c.fumpt.extraMayFire(o.Extra) {
		return VerdictUnknown
	}
	if tidy && !c.fumpt.fires() {
		if c.printsAs(f, src) {
			c.rememberClean(src)
			return VerdictClean
		}
		return VerdictUnknown
	}
	c.fumpt.unsure, c.fumpt.strict = false, true
	if !c.fumpt.fires() {
		return VerdictUnknown
	}
	if c.fumpt.retoken || tidy && c.printsAs(f, src) {
		return VerdictDirty
	}
	return VerdictUnknown
}

func newFumptCheck(f *vx.File, o gofumpt.Options, lang string) fumptCheck {
	return fumptCheck{f: f, octal: goversion.Compare(lang, "go1.13") >= 0, modulePrefix: modulePrefix(o.ModulePath)}
}

func modulePrefix(path string) string {
	if i := strings.IndexByte(path, '/'); i != -1 {
		return path[:i]
	}
	return path
}

func generated(f *vx.File) bool {
	pkg := f.TokOff[f.Tok[1]]
	for _, g := range f.Groups {
		for _, t := range f.Comments[g.Start:g.End] {
			if f.TokOff[t] > pkg {
				return false
			}
			if rxGenerated().MatchString(f.LitText(t)) {
				return true
			}
		}
	}
	return false
}

type fumptCheck struct {
	f            *vx.File
	octal        bool
	modulePrefix string
	unsure       bool
	strict       bool
	retoken      bool
}

type fumptFileRule struct {
	name string
	fire func(*fumptCheck) bool
}

type fumptNodeRule struct {
	name string
	fire func(*fumptCheck, vx.NodeID) bool
}

var fumptFileRules = [...]fumptFileRule{
	{"file: joins", (*fumptCheck).joinsFire},
	{"file: unseparated", (*fumptCheck).unseparatedFire},
	{"file: comments", (*fumptCheck).commentsFire},
}

var fumptNodeRules = [...]struct {
	kind vx.Kind
	rule fumptNodeRule
}{
	{vx.KindDeclStmt, fumptNodeRule{"var in func", (*fumptCheck).declStmt}},
	{vx.KindGenDecl, fumptNodeRule{"var group", (*fumptCheck).varGroup}},
	{vx.KindGenDecl, fumptNodeRule{"import group", (*fumptCheck).importGroup}},
	{vx.KindInterfaceType, fumptNodeRule{"interface", (*fumptCheck).interfaceType}},
	{vx.KindBlockStmt, fumptNodeRule{"block", (*fumptCheck).block}},
	{vx.KindCaseClause, fumptNodeRule{"case clause", (*fumptCheck).caseClause}},
	{vx.KindCommClause, fumptNodeRule{"comm clause", (*fumptCheck).commClause}},
	{vx.KindFieldList, fumptNodeRule{"field list", (*fumptCheck).fieldList}},
	{vx.KindParenExpr, fumptNodeRule{"parens", (*fumptCheck).parenExpr}},
	{vx.KindBasicLit, fumptNodeRule{"octal", (*fumptCheck).basicLit}},
	{vx.KindAssignStmt, fumptNodeRule{"assign", (*fumptCheck).assign}},
	{vx.KindCompositeLit, fumptNodeRule{"composite", (*fumptCheck).compositeLit}},
}

var fumptByKind = func() (byKind [256][]fumptNodeRule) {
	for _, e := range fumptNodeRules {
		byKind[e.kind] = append(byKind[e.kind], e.rule)
	}
	return byKind
}()

func (r *fumptCheck) fires() bool {
	for _, rule := range fumptFileRules {
		if rule.fire(r) {
			return true
		}
	}
	for id, k := range r.f.Kind {
		for _, rule := range fumptByKind[k] {
			if rule.fire(r, vx.NodeID(id)) {
				return true
			}
		}
	}
	return r.unsure && !r.strict
}

func (r *fumptCheck) tokens() bool {
	r.retoken = true
	return true
}

func (r *fumptCheck) uncommented(p1, p2 int) bool {
	lo, hi := r.between(p1, p2)
	return lo == hi
}

func (r *fumptCheck) pos(id vx.NodeID) int { return printer.Pos(r.f, id) }

func (r *fumptCheck) end(id vx.NodeID) int { return printer.End(r.f, id) }

func (r *fumptCheck) tokPos(t uint32) int {
	if t == vx.NoTok {
		return 0
	}
	return int(r.f.TokOff[t]) + 1
}

func (r *fumptCheck) line(p int) int {
	if p <= 0 {
		return 0
	}
	lo, hi := 0, len(r.f.Lines)
	for lo+1 < hi {
		mid := int(uint(lo+hi) >> 1)
		if int(r.f.Lines[mid]) < p {
			lo = mid
		} else {
			hi = mid
		}
	}
	return lo + 1
}

func (r *fumptCheck) tok(id vx.NodeID) token.Token { return r.f.TokKind[r.f.Tok[id]].Token() }

func (r *fumptCheck) groupPos(g int) int { return r.tokPos(r.f.Comments[r.f.Groups[g].Start]) }

func (r *fumptCheck) groupEnd(g int) int {
	return int(r.f.TokEnd[r.f.Comments[r.f.Groups[g].End-1]]) + 1
}

func (r *fumptCheck) between(p1, p2 int) (lo, hi int) {
	lo = r.firstGroupAt(p1, 0)
	return lo, r.firstGroupAt(p2, lo)
}

func (r *fumptCheck) firstGroupAt(p, lo int) int {
	hi := len(r.f.Groups)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if r.groupPos(mid) < p {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}

func (r *fumptCheck) isIdent(id vx.NodeID, name string) bool {
	return id != 0 && r.f.Kind[id] == vx.KindIdent && string(r.f.Name(r.f.Ident(id).NameID())) == name
}

func (r *fumptCheck) commentText(t uint32) []byte {
	b := r.f.TokText(t)
	if bytes.IndexByte(b, '\r') >= 0 {
		return []byte(r.f.LitText(t))
	}
	return b
}

func (r *fumptCheck) joinsFire() bool {
	decls := r.f.Root(1).Decls()
	for i := 1; i < len(decls); i++ {
		if r.joins(decls[i-1], decls[i]) {
			return r.tokens()
		}
	}
	return false
}

func (r *fumptCheck) unseparatedFire() bool {
	return !r.strict && r.unseparated(r.f.Root(1).Decls())
}

func (r *fumptCheck) joins(start, cont vx.NodeID) bool {
	f := r.f
	if f.Kind[start] != vx.KindGenDecl || f.Kind[cont] != vx.KindGenDecl || r.cgo(start) || r.directive(f.GenDecl(start).Doc()) {
		return false
	}
	if r.tok(start) != r.tok(cont) || f.GenDecl(cont).Lparen() != vx.NoTok || r.cgo(cont) {
		return false
	}
	last := r.line(r.pos(start))
	if last >= r.line(r.pos(cont))-1 {
		return true
	}
	doc := f.GenDecl(cont).Doc()
	if doc == 0 {
		return false
	}
	g := f.Groups[doc-1]
	for i, t := range f.Comments[g.Start:g.End] {
		if r.line(r.tokPos(t)) != last+1+i || r.directiveText(r.commentText(t)) {
			return false
		}
	}
	return true
}

func (r *fumptCheck) cgo(d vx.NodeID) bool {
	g := r.f.GenDecl(d)
	if r.tok(d) != token.IMPORT || len(g.Specs()) != 1 {
		return false
	}
	path, ok := r.importPath(g.Specs()[0])
	return !ok || string(path) == "C"
}

func (r *fumptCheck) importPath(spec vx.NodeID) ([]byte, bool) {
	text := r.f.TokText(r.f.Tok[r.f.ImportSpec(spec).Path()])
	if len(text) >= 2 && bytes.IndexByte(text, '\\') < 0 && (text[0] == '"' || text[0] == '`') && text[len(text)-1] == text[0] {
		return text[1 : len(text)-1], true
	}
	path, err := strconv.Unquote(string(text))
	if err != nil {
		r.unsure = true
		return nil, false
	}
	return []byte(path), true
}

func (r *fumptCheck) directive(doc uint32) bool {
	if doc == 0 {
		return false
	}
	g := r.f.Groups[doc-1]
	for _, t := range r.f.Comments[g.Start:g.End] {
		if r.directiveText(r.commentText(t)) {
			return true
		}
	}
	return false
}

func (r *fumptCheck) directiveText(text []byte) bool {
	return rxCommentDirective().Match(bytes.TrimPrefix(text, []byte("//")))
}

func (r *fumptCheck) unseparated(decls []vx.NodeID) bool {
	f := r.f
	lastMulti := false
	lastEnd := r.end(f.Root(1).Name())
	for _, d := range decls {
		p := r.pos(d)
		effectiveEnd := lastEnd
		lastEndLine := r.line(lastEnd)
		lo, hi := r.between(lastEnd, p)
		if r.strict && hi > lo {
			lastMulti, lastEnd = false, r.end(d)
			continue
		}
		for g := lo; g < hi; g++ {
			if r.line(r.groupPos(g)) != lastEndLine {
				p = r.groupPos(g)
				break
			}
			effectiveEnd = r.groupEnd(g)
		}
		multi := r.line(p) < r.line(r.end(d)-1)
		if !r.strict && f.Kind[d] == vx.KindFuncDecl && !multi && f.FuncDecl(d).Body() != 0 && r.end(d)-r.pos(d) > 100 {
			multi = true
		}
		if multi && lastMulti && r.line(effectiveEnd)+1 == r.line(p) {
			return true
		}
		lastMulti = multi
		lastEnd = r.end(d)
	}
	return false
}

func (r *fumptCheck) commentsFire() bool {
	if r.strict {
		return false
	}
	for g := range r.f.Groups {
		if r.commentGroupFires(g) {
			return true
		}
	}
	return false
}

func (r *fumptCheck) commentGroupFires(g int) bool {
	f := r.f
	spaced := false
	grp := f.Groups[g]
	for _, t := range f.Comments[grp.Start:grp.End] {
		text := r.commentText(t)
		if bytes.HasPrefix(text, []byte("//gofumpt:diagnose")) {
			return !r.strict
		}
		if r.line(r.tokPos(t)) == 1 && rxShebangComment().Match(text) {
			return false
		}
		body, ok := bytes.CutPrefix(text, []byte("//"))
		if !ok || rxCommentDirective().Match(body) {
			return false
		}
		c, _ := utf8.DecodeRune(body)
		if !unicode.IsLetter(c) && !unicode.IsNumber(c) && !unicode.IsSpace(c) {
			return false
		}
		spaced = spaced || !unicode.IsSpace(c)
	}
	return spaced && !r.looksLikeCode(grp) && r.tokens()
}

func (r *fumptCheck) looksLikeCode(grp vx.Group) bool {
	cg := &ast.CommentGroup{}
	for _, t := range r.f.Comments[grp.Start:grp.End] {
		cg.List = append(cg.List, &ast.Comment{Text: string(r.commentText(t))})
	}
	src := "package p\nfunc _() {\n" + cg.Text() + "}\n"
	file, err := parser.ParseFile(token.NewFileSet(), "", src, parser.SkipObjectResolution|parser.AllErrors)
	if err != nil {
		return false
	}
	fn, _ := file.Decls[0].(*ast.FuncDecl)
	if fn == nil || fn.Body == nil {
		return false
	}
	for _, stmt := range fn.Body.List {
		if !trivialStmt(stmt) {
			return true
		}
	}
	return false
}

func trivialStmt(stmt ast.Stmt) bool {
	switch s := stmt.(type) {
	case *ast.ExprStmt:
		return identPath(s.X)
	case *ast.LabeledStmt:
		return trivialStmt(s.Stmt)
	case *ast.EmptyStmt:
		return true
	}
	return false
}

func identPath(expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.Ident:
		return true
	case *ast.SelectorExpr:
		return identPath(e.X)
	}
	return false
}

func (r *fumptCheck) declStmt(id vx.NodeID) bool {
	d := r.f.DeclStmt(id).Decl()
	if r.f.Kind[d] != vx.KindGenDecl || r.tok(d) != token.VAR {
		return false
	}
	specs := r.f.GenDecl(d).Specs()
	return len(specs) == 1 && r.f.ValueSpec(specs[0]).Type() == 0 && r.tokens()
}

func (r *fumptCheck) varGroup(id vx.NodeID) bool {
	g := r.f.GenDecl(id)
	return r.tok(id) == token.VAR && len(g.Specs()) == 1 && g.Lparen() != vx.NoTok && g.Doc() == 0 && r.tokens()
}

func (r *fumptCheck) importGroup(id vx.NodeID) bool {
	return r.tok(id) == token.IMPORT && r.f.GenDecl(id).Lparen() != vx.NoTok && r.stdImportsMove(id)
}

func (r *fumptCheck) stdImportsMove(id vx.NodeID) bool {
	f := r.f
	firstGroup := true
	lastEnd := r.pos(id)
	var firstOther, lastStd vx.NodeID
	others := 0
	for i, s := range f.GenDecl(id).Specs() {
		if lo, hi := r.between(lastEnd, r.pos(s)); hi > lo {
			lastEnd = r.groupEnd(hi - 1)
		}
		if i > 0 && firstGroup && r.line(r.pos(s)) > r.line(lastEnd)+1 {
			firstGroup = false
		} else {
			lastEnd = r.end(s)
		}
		path, ok := r.importPath(s)
		if !ok {
			return true
		}
		is := f.ImportSpec(s)
		commented := is.Doc() != 0 || is.Comment() != 0
		if r.thirdParty(path) || !firstGroup && is.Name() != 0 || (!firstGroup || others > 0) && commented {
			if others == 0 {
				firstOther = s
			}
			others++
			continue
		}
		if !firstGroup || others > 0 {
			return r.tokens()
		}
		lastStd = s
	}
	return !r.strict && lastStd != 0 && others > 0 && r.line(r.end(lastStd))+1 >= r.line(r.pos(firstOther))
}

func (r *fumptCheck) thirdParty(path []byte) bool {
	period, slash := bytes.IndexByte(path, '.'), bytes.IndexByte(path, '/')
	if period > 0 && (slash == -1 || period < slash) || bytes.HasPrefix(path, []byte("test/")) || bytes.HasPrefix(path, []byte("example/")) {
		return true
	}
	rest, ok := bytes.CutPrefix(path, []byte(r.modulePrefix))
	return ok && (len(rest) == 0 || rest[0] == '/')
}

func (r *fumptCheck) interfaceType(id vx.NodeID) bool {
	methods := r.f.FieldList(r.f.InterfaceType(id).Methods()).List()
	if len(methods) == 0 {
		return false
	}
	kw := r.tokPos(r.f.Tok[id])
	to := r.pos(methods[0])
	if lo, hi := r.between(kw, to); hi > lo {
		if r.strict {
			return false
		}
		to = r.groupPos(lo)
	}
	return r.line(to) > r.line(kw)+1
}

func (r *fumptCheck) stmts(list []vx.NodeID) bool {
	f := r.f
	for i := 1; i < len(list); i++ {
		s, prev := list[i], list[i-1]
		if f.Kind[s] != vx.KindIfStmt || f.Kind[prev] != vx.KindAssignStmt {
			continue
		}
		as := f.AssignStmt(prev)
		if op := r.tok(prev); op != token.DEFINE && op != token.ASSIGN {
			continue
		}
		lhs := as.Lhs()
		if !r.isIdent(lhs[len(lhs)-1], "err") {
			continue
		}
		ifs := f.IfStmt(s)
		cond := ifs.Cond()
		if f.Kind[cond] != vx.KindBinaryExpr || ifs.Init() != 0 || ifs.Else() != 0 || r.tok(cond) != token.NEQ {
			continue
		}
		if !r.isIdent(f.BinaryExpr(cond).X(), "err") || !r.isIdent(f.BinaryExpr(cond).Y(), "nil") {
			continue
		}
		if r.line(r.pos(s)) > r.line(r.end(prev))+1 && (!r.strict || r.uncommented(r.end(prev), r.pos(s))) {
			return true
		}
	}
	return false
}

func (r *fumptCheck) span(list []vx.NodeID, lo, hi int) (bodyPos, bodyEnd int) {
	if len(list) > 0 {
		bodyPos, bodyEnd = r.pos(list[0]), r.end(list[len(list)-1])
	}
	if hi > lo {
		if p := r.groupPos(lo); bodyPos == 0 || p < bodyPos {
			bodyPos = p
		}
		if e := r.groupEnd(hi - 1); e > bodyEnd {
			bodyEnd = e
		}
	}
	return bodyPos, bodyEnd
}

func (r *fumptCheck) block(id vx.NodeID) bool {
	f := r.f
	b := f.BlockStmt(id)
	list := b.List()
	if r.stmts(list) {
		return true
	}
	lbrace, rbrace := r.tokPos(b.Tok()), r.tokPos(b.Rbrace())
	lo, hi := r.between(lbrace, rbrace)
	if len(list) == 0 && hi == lo {
		return r.line(rbrace) > r.line(lbrace)+1
	}
	var sign, cond vx.NodeID
	parent := f.Parent(id)
	switch f.Kind[parent] {
	case vx.KindFuncDecl:
		sign = f.FuncDecl(parent).Type()
	case vx.KindFuncLit:
		sign = f.FuncLit(parent).Type()
	case vx.KindIfStmt:
		cond = f.IfStmt(parent).Cond()
	case vx.KindForStmt:
		cond = f.ForStmt(parent).Cond()
	}
	if len(list) > 1 && sign == 0 {
		return false
	}
	if r.strict {
		return hi == lo && r.edgeBlank(list, lbrace, rbrace, cond)
	}
	bodyPos, bodyEnd := r.span(list, lo, hi)
	if r.line(rbrace) > r.line(bodyEnd)+1 {
		return true
	}
	if cond != 0 && r.line(r.pos(cond)) != r.line(r.end(cond)) {
		return false
	}
	if sign != 0 && !r.strict && r.signatureSplits(sign, r.tokPos(f.Tok[parent])) {
		return true
	}
	return r.line(bodyPos) > r.line(lbrace)+1
}

func (r *fumptCheck) edgeBlank(list []vx.NodeID, lbrace, rbrace int, cond vx.NodeID) bool {
	if len(list) == 0 {
		return false
	}
	last := r.end(list[len(list)-1])
	if r.line(rbrace) > r.line(last)+1 && r.uncommented(last, rbrace) {
		return true
	}
	if cond != 0 && r.line(r.pos(cond)) != r.line(r.end(cond)) {
		return false
	}
	first := r.pos(list[0])
	return r.line(first) > r.line(lbrace)+1 && r.uncommented(lbrace, first)
}

func (r *fumptCheck) signatureSplits(sign vx.NodeID, start int) bool {
	ft := r.f.FuncType(sign)
	endLine := r.line(r.end(sign))
	if r.line(start) == endLine {
		return false
	}
	params := ft.Params()
	if r.closingSplits(params, endLine) {
		return true
	}
	res := ft.Results()
	if res == 0 {
		return false
	}
	results := r.f.FieldList(res).List()
	if len(results) == 0 {
		return false
	}
	last := r.line(r.end(results[len(results)-1]))
	onParamClosing := params != 0 && last == r.line(r.tokPos(r.f.FieldList(params).Closing()))
	return !onParamClosing && r.closingSplits(res, endLine)
}

func (r *fumptCheck) closingSplits(fl vx.NodeID, endLine int) bool {
	if fl == 0 {
		return false
	}
	l := r.f.FieldList(fl)
	list := l.List()
	if len(list) == 0 {
		return false
	}
	closing := r.tokPos(l.Closing())
	closeLine := r.line(closing)
	if r.line(r.tokPos(l.Tok())) == closeLine {
		return false
	}
	lastEnd := r.end(list[len(list)-1])
	lastLine := r.line(lastEnd)
	if lastLine == closeLine && lastLine == endLine {
		return true
	}
	if lo, hi := r.between(lastEnd, closing); hi > lo {
		g := r.line(r.groupEnd(hi - 1))
		return g == closeLine && g == endLine
	}
	return false
}

func (r *fumptCheck) caseClause(id vx.NodeID) bool {
	c := r.f.CaseClause(id)
	if r.stmts(c.Body()) {
		return true
	}
	kw, colon := r.tokPos(c.Tok()), r.tokPos(c.Colon())
	if r.strict || r.line(kw) == r.line(colon) {
		return false
	}
	lo, hi := r.between(kw, colon)
	return hi == lo && r.tokenBytes(c.Tok(), c.Colon()) <= shortLineLimit
}

const shortLineLimit = 60

func (r *fumptCheck) tokenBytes(from, to uint32) int {
	n := 0
	for t := from; t <= to; t++ {
		if k := r.f.TokKind[t]; k != scan.Comment && k != scan.Semicolon && k != scan.AutoSemi {
			n += int(r.f.TokEnd[t] - r.f.TokOff[t])
		}
	}
	return n
}

func (r *fumptCheck) commClause(id vx.NodeID) bool { return r.stmts(r.f.CommClause(id).Body()) }

func (r *fumptCheck) fieldList(id vx.NodeID) bool {
	p, e := r.pos(id), r.end(id)
	list := r.f.FieldList(id).List()
	lo, hi := r.between(p, e)
	if len(list) == 0 && hi == lo {
		return r.line(p) < r.line(e)
	}
	if r.strict && hi > lo {
		return false
	}
	bodyPos, bodyEnd := r.span(list, lo, hi)
	return r.line(bodyPos) > r.line(p)+1 || r.line(e) > r.line(bodyEnd)+1
}

func (r *fumptCheck) parenExpr(id vx.NodeID) bool {
	pe := r.f.ParenExpr(id)
	x := pe.X()
	if r.f.Kind[x] == vx.KindParenExpr {
		return r.tokens()
	}
	if lo, hi := r.between(r.tokPos(pe.Tok()), r.tokPos(pe.Rparen())); hi > lo {
		return false
	}
	return !r.keepParens(x, true) && r.tokens()
}

func (r *fumptCheck) keepParens(x vx.NodeID, outermost bool) bool {
	f := r.f
	switch f.Kind[x] {
	case vx.KindCompositeLit:
		return true
	case vx.KindCallExpr:
		return r.keepParens(f.CallExpr(x).Fun(), false)
	case vx.KindSelectorExpr:
		return r.keepParens(f.SelectorExpr(x).X(), false)
	case vx.KindIndexExpr:
		return r.keepParens(f.IndexExpr(x).X(), false)
	case vx.KindIndexListExpr:
		return r.keepParens(f.IndexListExpr(x).X(), false)
	case vx.KindSliceExpr:
		return r.keepParens(f.SliceExpr(x).X(), false)
	case vx.KindTypeAssertExpr:
		return r.keepParens(f.TypeAssertExpr(x).X(), false)
	case vx.KindBinaryExpr, vx.KindUnaryExpr, vx.KindStarExpr, vx.KindChanType, vx.KindArrayType, vx.KindMapType,
		vx.KindFuncType, vx.KindInterfaceType, vx.KindStructType:
		return outermost
	}
	return false
}

func (r *fumptCheck) basicLit(id vx.NodeID) bool {
	if !r.octal {
		return false
	}
	text := r.f.TokText(r.f.Tok[id])
	if len(text) < 2 || text[0] != '0' {
		return false
	}
	for _, c := range text[1:] {
		if c != '_' && (c < '0' || c > '7') {
			return false
		}
	}
	return r.tokens()
}

func (r *fumptCheck) assign(id vx.NodeID) bool {
	rhs := r.f.AssignStmt(id).Rhs()
	if len(rhs) != 1 || r.f.Kind[rhs[0]] == vx.KindBinaryExpr {
		return false
	}
	op, at := r.tokPos(r.f.Tok[id]), r.pos(rhs[0])
	if lo, hi := r.between(op, at); hi > lo {
		return false
	}
	return r.line(at) > r.line(op)
}

func (r *fumptCheck) compositeLit(id vx.NodeID) bool {
	f := r.f
	cl := f.CompositeLit(id)
	elts := cl.Elts()
	if len(elts) == 0 {
		return false
	}
	if r.strict {
		return false
	}
	open := r.tokPos(cl.Tok())
	openLine, closeLine := r.line(open), r.line(r.tokPos(cl.Rbrace()))
	if openLine == closeLine {
		return false
	}
	around, apart := false, false
	lastEnd, lastLine := open, openLine
	for i, e := range elts {
		p := r.pos(e)
		if lo, hi := r.between(lastEnd, p); hi > lo {
			p = r.groupPos(lo)
		}
		if cur := r.line(p); cur > lastLine {
			if i > 0 {
				apart = true
			} else if around = true; cur > openLine+1 {
				return true
			}
		}
		lastEnd = r.end(e)
		lastLine = r.line(lastEnd)
	}
	around = around || closeLine > lastLine
	if (around || apart) && (openLine == r.line(r.pos(elts[0])) || closeLine == r.line(r.end(elts[len(elts)-1]))) {
		return true
	}
	if !apart {
		return false
	}
	for i := 1; i < len(elts); i++ {
		a, b := elts[i-1], elts[i]
		if (f.Kind[a] == vx.KindCompositeLit || f.Kind[b] == vx.KindCompositeLit) && r.line(r.end(a)) == r.line(r.pos(b)) {
			return true
		}
	}
	return false
}
