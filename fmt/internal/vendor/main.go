// Command vendor copies the pinned upstream formatter code that vxfmt ports, from GOROOT and the module cache, into
// fmt/internal: run it from the fmt module with the pinned Go toolchain, `go run ./internal/vendor`.
package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/build"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const (
	goVersion    = "go1.27.3"
	toolsModule  = "golang.org/x/tools@v0.53.0"
	internalPath = "github.com/versatile-sh/vxc/fmt/internal/"
)

type patch struct{ old, new string }

type unit struct {
	from    string
	to      string
	pkg     string
	origin  string
	drop    []string
	fields  map[string][]string
	patches []patch
	post    []patch
	printer bool
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	goroot := build.Default.GOROOT
	if v, err := os.ReadFile(filepath.Join(goroot, "VERSION")); err != nil || !bytes.HasPrefix(v, []byte(goVersion+"\n")) {
		return fmt.Errorf("vendor needs the %s toolchain at %s", goVersion, goroot)
	}
	modcache := filepath.Join(build.Default.GOPATH, "pkg", "mod")
	if v, ok := os.LookupEnv("GOMODCACHE"); ok && v != "" {
		modcache = v
	}
	tools := filepath.Join(modcache, toolsModule)
	for _, u := range units(goroot, tools) {
		if err := u.write(); err != nil {
			return fmt.Errorf("%s: %w", u.from, err)
		}
	}
	return nil
}

func units(goroot, tools string) []unit {
	gofmt := filepath.Join(goroot, "src", "cmd", "gofmt")
	imports := filepath.Join(tools, "internal", "imports")
	stdlib := filepath.Join(tools, "internal", "stdlib")
	std := goVersion + " src/"
	xt := toolsModule + " "
	printer := filepath.Join(goroot, "src", "go", "printer")
	return []unit{
		{from: filepath.Join(printer, "printer.go"), to: "internal/goprinter/printer.go", pkg: "goprinter", origin: std + "go/printer/printer.go",
			patches: slices.Concat(oneLinePrinter, binaryChainPrinter, alignedPrinter, bracedCommentPrinter)},
		{from: filepath.Join(printer, "nodes.go"), to: "internal/goprinter/nodes.go", pkg: "goprinter", origin: std + "go/printer/nodes.go",
			patches: slices.Concat(oneLineNodeSize, binaryChainNodes, usedSizes)},
		{from: filepath.Join(printer, "comment.go"), to: "internal/goprinter/comment.go", pkg: "goprinter", origin: std + "go/printer/comment.go"},
		{from: filepath.Join(printer, "math.go"), to: "internal/goprinter/math.go", pkg: "goprinter", origin: std + "go/printer/math.go"},
		{from: filepath.Join(printer, "gobuild.go"), to: "internal/goprinter/gobuild.go", pkg: "goprinter", origin: std + "go/printer/gobuild.go"},
		{from: filepath.Join(gofmt, "simplify.go"), to: "internal/gofmt/simplify.go", pkg: "gofmt", origin: std + "cmd/gofmt/simplify.go"},
		{from: filepath.Join(gofmt, "rewrite.go"), to: "internal/gofmt/rewrite.go", pkg: "gofmt", origin: std + "cmd/gofmt/rewrite.go",
			drop: []string{"initRewrite", "parseExpr"}},
		{from: filepath.Join(gofmt, "internal.go"), to: "internal/gofmt/internal.go", pkg: "gofmt", origin: std + "cmd/gofmt/internal.go", printer: true},
		{from: filepath.Join(goroot, "src", "internal", "diff", "diff.go"), to: "internal/diff/diff.go", pkg: "diff", origin: std + "internal/diff/diff.go"},
		{from: filepath.Join(stdlib, "stdlib.go"), to: "internal/stdlib/stdlib.go", pkg: "stdlib", origin: xt + "internal/stdlib/stdlib.go",
			post: []patch{{old: "_, ok := PackageSymbols[path]", new: "_, ok := PackageSymbols()[path]"}}},
		{from: filepath.Join(stdlib, "manifest.go"), to: "internal/stdlib/manifest.go", pkg: "stdlib", origin: xt + "internal/stdlib/manifest.go",
			post: lazyManifest},
		{from: filepath.Join(imports, "source.go"), to: "internal/goimports/source.go", pkg: "goimports", origin: xt + "internal/imports/source.go"},
		{from: filepath.Join(imports, "sortimports.go"), to: "internal/goimports/sortimports.go", pkg: "goimports", origin: xt + "internal/imports/sortimports.go"},
		{from: filepath.Join(imports, "imports.go"), to: "internal/goimports/imports.go", pkg: "goimports", origin: xt + "internal/imports/imports.go",
			drop:   []string{"Process", "FixImports", "ApplyFixes"},
			post:   lazyImportLine,
			fields: map[string][]string{"Options": {"Env"}}},
		{from: filepath.Join(imports, "fix.go"), to: "internal/goimports/fix.go", pkg: "goimports", origin: xt + "internal/imports/fix.go",
			post: []patch{{old: "stdlib.PackageSymbols", new: "stdlib.PackageSymbols()"}},
			drop: []string{"fixImports", "fixImportsDefault", "getFixes", "getCandidatePkgs", "ScoreImportPaths", "PrimeCache",
				"GetAllCandidates", "GetImportPaths", "PackageExport", "GetPackageExports", "requiredGoEnvVars", "ProcessEnv",
				"Resolver", "scanCallback", "gopathResolver", "newGopathResolver", "importPathToName", "filterRoots",
				"candidateImportName", "parseOtherFiles", "loadExportsFromFiles", "sortSymbols"},
			patches: []patch{
				{old: "otherFiles           []*ast.File // sibling files.", new: "otherFiles           []*sibling  // sibling files."},
				{old: "if p.f.Name.Name == otherFile.Name.Name {\n\t\t\taddGlobals(otherFile, globals)\n\t\t}\n\t\tp.candidates = append(p.candidates, collectImports(otherFile)...)",
					new: "if p.f.Name.Name == otherFile.pkg {\n\t\t\totherFile.addGlobals(globals)\n\t\t}\n\t\tp.candidates = append(p.candidates, otherFile.importInfos()...)"},
				{old: "refs := collectReferences(f)\n\t\timports := collectImports(f)\n\t\timportsByName", new: "refs := f.references()\n\t\timports := f.importInfos()\n\t\timportsByName"},
				{old: "otherFiles, err := parseOtherFiles(ctx, fset, srcDir, filename)", new: "otherFiles, err := siblingsOf(ctx, source, srcDir, filename)"},
				{old: "\tctx, done := event.Start(ctx, \"imports.addExternalCandidates\")\n\tdefer done()\n\n", new: ""},
				{old: "refs References, filename string, ix *modindex.Index) error {", new: "refs References, filename string) error {"},
				{old: "addExternalCandidates(ctx, p, p.missingRefs, filename, ix)", new: "addExternalCandidates(ctx, p, p.missingRefs, filename)"},
				{old: "\tfor left := range refs {\n\t\tif left == \"rand\" {", new: "\tnames := make([]string, 0, len(refs))\n\tfor left := range refs {\n\t\tnames = append(names, left)\n\t}\n\tsort.Strings(names)\n\tfor _, left := range names {\n\t\tif left == \"rand\" {"},
				{old: "\t\tfor importPath := range stdlib.PackageSymbols {\n\t\t\tif path.Base(importPath) == left {\n\t\t\t\tadd(importPath)\n\t\t\t}\n\t\t}\n",
					new: "\t\tvar paths []string\n\t\tfor importPath := range stdlib.PackageSymbols {\n\t\t\tif path.Base(importPath) == left {\n\t\t\t\tpaths = append(paths, importPath)\n\t\t\t}\n\t\t}\n\t\tsort.Strings(paths)\n\t\tfor _, importPath := range paths {\n\t\t\tadd(importPath)\n\t\t}\n"},
				{old: modindexBlock, new: ""},
				{old: indexCandidates, new: ""},
			}},
	}
}

var lazyManifest = []patch{
	{old: "package stdlib\n", new: "package stdlib\n\nimport \"sync\"\n"},
	{old: "var PackageSymbols = map[string][]Symbol{", new: "var PackageSymbols = sync.OnceValue(func() map[string][]Symbol {\n\treturn map[string][]Symbol{"},
	{old: "\t},\n}\n", new: "\t},\n\t}\n})\n"},
}

var lazyImportLine = []patch{
	{old: "\t\"bytes\"\n", new: "\t\"bytes\"\n\t\"sync\"\n"},
	{old: "var impLine = regexp.MustCompile(`^\\s+(?:[\\w\\.]+\\s+)?\"(.+?)\"`)", new: "var impLine = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`^\\s+(?:[\\w\\.]+\\s+)?\"(.+?)\"`) })"},
	{old: "impLine.FindStringSubmatch", new: "impLine().FindStringSubmatch"},
}

var bracedCommentPrinter = []patch{
	{old: "\tif pos.Line == p.last.Line && (prev == nil || prev.Text[1] != '/') {", new: "\tjoined := tok == token.LBRACE && p.impliedSemi\n\tif (pos.Line == p.last.Line || joined) && (prev == nil || prev.Text[1] != '/') {"},
	{old: "\t\t\tif pos.Line == next.Line {\n", new: "\t\t\tif pos.Line == next.Line || joined {\n"},
	{old: "last.Text[1] == '*' && p.lineFor(last.Pos()) == next.Line &&", new: "last.Text[1] == '*' && (p.lineFor(last.Pos()) == next.Line || tok == token.LBRACE && p.impliedSemi) &&"},
}

var oneLinePrinter = []patch{
	{old: "\tIndent   int  // default: 0 (all code is indented at least by this much)\n}", new: "\tIndent   int  // default: 0 (all code is indented at least by this much)\n\tsizing   bool\n}"},
	{old: "\tfor i := 0; i < n; i++ {\n\t\tp.output = append(p.output, ch)\n\t}", new: "\tif p.sizing && (ch == '\\n' || ch == '\\f') {\n\t\tpanic(multiline{})\n\t}\n\tfor i := 0; i < n; i++ {\n\t\tp.output = append(p.output, ch)\n\t}"},
	{old: "\tif isLit {\n\t\t// Protect s", new: "\tif p.sizing && strings.ContainsAny(s, \"\\n\\f\") {\n\t\tpanic(multiline{})\n\t}\n\n\tif isLit {\n\t\t// Protect s"},
	{old: "func (cfg *Config) fprint(", new: oneLineFprint + "func (cfg *Config) fprint("},
}

const oneLineFprint = `type multiline struct{}

func (multiline) Error() string { return "printer: node does not fit on one line" }

func (cfg *Config) fprintOneLine(output io.Writer, fset *token.FileSet, node any, nodeSizes map[ast.Node]int) (err error) {
	defer func() {
		if r := recover(); r != nil {
			if _, ok := r.(multiline); !ok {
				panic(r)
			}
			err = multiline{}
		}
	}()
	return cfg.fprint(output, fset, node, nodeSizes)
}

`

var binaryChainPrinter = []patch{
	{old: "\t// Cache of already computed node sizes.\n\tnodeSizes map[ast.Node]int\n",
		new: "\t// Cache of already computed node sizes.\n\tnodeSizes map[ast.Node]int\n\n" + binaryChainFields},
}

const binaryChainFields = `	// Results of walkBinary for the left operands of the binary
	// expression being printed, and the operand that will ask for
	// its result next; see walkBinary.
	binaryRuns []binaryRun
	binaryNext *ast.BinaryExpr
	binaryWalks int
`

var binaryChainNodes = []patch{
	{old: "func walkBinary(e *ast.BinaryExpr) (has4, has5 bool, maxProblem int) {\n", new: binaryChainWalk},
	{old: "\t\th4, h5, mp := walkBinary(l)\n", new: binaryChainLeft},
	{old: "\t\th4, h5, mp := walkBinary(r)\n", new: "\t\th4, h5, mp := p.walkBinary1(r, false)\n"},
	{old: "func cutoff(e *ast.BinaryExpr, depth int) int {\n\thas4, has5, maxProblem := walkBinary(e)\n",
		new: "func (p *printer) cutoff(e *ast.BinaryExpr, depth int) int {\n\thas4, has5, maxProblem := p.walkBinary(e)\n"},
	{old: "\tp.setPos(expr.Pos())\n\n\tswitch x := expr.(type) {\n\tcase *ast.BadExpr:", new: binaryChainSetPos},
	{old: "p.binaryExpr(x, prec1, cutoff(x, depth), depth)", new: "p.binaryExpr(x, prec1, p.cutoff(x, depth), depth)"},
}

const binaryChainLeft = `		h4, h5, mp := p.walkBinary1(l, spine)
		if spine {
			info := binaryInfo{h4, h5, mp}
			if n := len(p.binaryRuns); n == 0 || p.binaryRuns[n-1].info != info {
				p.binaryRuns = append(p.binaryRuns, binaryRun{l, info})
			}
		}
`

const binaryChainSetPos = `	// The position of a binary expression is that of its leftmost operand,
	// which binaryExpr sets anyway unless it adds parentheses. Skipping it
	// avoids walking the left spine of a chain once per link.
	if x, ok := expr.(*ast.BinaryExpr); !ok || x.Op.Precedence() < prec1 {
		p.setPos(expr.Pos())
	}

	switch x := expr.(type) {
	case *ast.BadExpr:`

const binaryChainWalk = `// binaryInfo is the result of walkBinary for a binary expression.
type binaryInfo struct {
	has4, has5 bool
	maxProblem int
}

// A binaryRun is a run of consecutive left operands of a chain of binary
// expressions that have the same binaryInfo. The run starts at its
// innermost expression, first, and extends outward.
type binaryRun struct {
	first *ast.BinaryExpr
	info  binaryInfo
}

// walkBinary reports what cutoff needs to know about the binary expression e
// and its operands.
//
// The left operands of a chain such as a + b + c + ... are printed outermost
// first, and each of them asks for its own result. To walk the chain once
// instead of once per operand, the walk of the outermost expression records
// the results of its left operands in p.binaryRuns, and each operand takes
// its result from there when it is printed. The result can only grow from
// an operand to the expression that holds it, so a chain of any length
// has at most a handful of runs.
func (p *printer) walkBinary(e *ast.BinaryExpr) (has4, has5 bool, maxProblem int) {
	var info binaryInfo
	if n := len(p.binaryRuns); n > 0 && e == p.binaryNext {
		run := p.binaryRuns[n-1]
		info = run.info
		if run.first == e {
			p.binaryRuns = p.binaryRuns[:n-1]
		}
	} else {
		p.binaryRuns = p.binaryRuns[:0]
		info.has4, info.has5, info.maxProblem = p.walkBinary1(e, true)
	}
	// The next result to be asked for is that of the left operand of e,
	// if walkBinary1 walked it.
	p.binaryNext = nil
	if l, ok := e.X.(*ast.BinaryExpr); ok && l.Op.Precedence() >= e.Op.Precedence() {
		p.binaryNext = l
	}
	return info.has4, info.has5, info.maxProblem
}

// walkBinary1 implements walkBinary. If spine is set, e is the outermost
// expression or one of its chain of left operands, and the results of its
// left operands are recorded in p.binaryRuns.
func (p *printer) walkBinary1(e *ast.BinaryExpr, spine bool) (has4, has5 bool, maxProblem int) {
	p.binaryWalks++
`

var alignedPrinter = []patch{
	{old: "\tp.fixGoBuildLines()\n\n\t// redirect output through a trimmer",
		new: "\tp.fixGoBuildLines()\n\n\tif cfg.Mode&(RawFormat|UseSpaces|TabIndent) == UseSpaces|TabIndent && cfg.Tabwidth == 8 {\n\t\treturn alignTo(output, p.output)\n\t}\n\n\t// redirect output through a trimmer"},
}

var usedSizes = []patch{
	{old: "\t\tsize = p.nodeSize(x, infinity)\n\t\tpair, isPair := x.(*ast.KeyValueExpr)\n",
		new: "\t\tsize = infinity + 1\n\t\tif prev.IsValid() && next.IsValid() {\n\t\t\tsize = p.nodeSize(x, infinity)\n\t\t}\n\t\tpair, isPair := x.(*ast.KeyValueExpr)\n"},
	{old: "\tsize = maxSize + 1 // assume n doesn't fit\n\tp.nodeSizes[n] = size\n",
		new: "\tsize = maxSize + 1 // assume n doesn't fit\n\tp.nodeSizes[n] = size\n\tif w, ok := p.shortcutSize(n, maxSize); ok {\n\t\tif w <= maxSize {\n\t\t\tsize = w\n\t\t\tp.nodeSizes[n] = size\n\t\t}\n\t\treturn\n\t}\n"},
}

var oneLineNodeSize = []patch{
	{old: "\tcfg := Config{Mode: RawFormat}\n\tvar counter sizeCounter\n\tif err := cfg.fprint(&counter, p.fset, n, p.nodeSizes); err != nil {",
		new: "\tcfg := Config{Mode: RawFormat, sizing: true}\n\tvar counter sizeCounter\n\tif err := cfg.fprintOneLine(&counter, p.fset, n, p.nodeSizes); err != nil {"},
}

const modindexBlock = `	// If there is an Index for the GOMODCACHE, remember that, and later make it so that the
	// directory walk doesn't go into the module cache, since we already have all the information.
	var ix *modindex.Index
	if src, ok := source.(*ProcessEnvSource); ok {
		var err error
		if ix, err = modindex.Read(src.env.Env["GOMODCACHE"]); err != nil {
			ix = nil // don't use it if there was an error
		}
	}

	if ix != nil {
		src, ok := p.source.(*ProcessEnvSource)
		if ok {
			// For safety, clone the env so that we don't modify the caller's env.
			env := *src.env
			env.Env = maps.Clone(src.env.Env)
			src.env = &env
			// avoid looking in the module cache, as we have the index instead:
			// This makes a later call to newModuleresolver (from
			// LoadPackageNames) produce a resolver that will not look
			// in the module cache
			src.env.Env["GOMODCACHE"] = ""
		}
	}
`

const indexCandidates = `	// Add candidates from the module cache.
	if ix != nil {
		for k, v := range refs {
			for n := range v {
				cands := ix.Lookup(k, n, false)
				for _, cand := range cands {
					x := &Result{
						&ImportInfo{ImportPath: cand.ImportPath},
						&PackageInfo{Name: cand.PkgName,
							Exports: map[string]bool{cand.Name: true},
						},
					}
					results = append(results, x)
				}
			}
		}
	}

`

func (u unit) write() error {
	src, err := os.ReadFile(u.from)
	if err != nil {
		return err
	}
	text := string(src)
	for _, p := range u.patches {
		if !strings.Contains(text, p.old) {
			return fmt.Errorf("patch not found: %q", firstLine(p.old))
		}
		text = strings.Replace(text, p.old, p.new, 1)
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, u.from, text, parser.ParseComments)
	if err != nil {
		return err
	}
	f.Name.Name = u.pkg
	removeDecls(f, u.drop)
	removeFields(f, u.fields)
	retarget(f, u.printer)
	pruneImports(f)
	var buf bytes.Buffer
	if err := format.Node(&buf, fset, f); err != nil {
		return err
	}
	out := buf.Bytes()
	for _, p := range u.post {
		if !bytes.Contains(out, []byte(p.old)) {
			return fmt.Errorf("post patch not found: %q", firstLine(p.old))
		}
		out = bytes.ReplaceAll(out, []byte(p.old), []byte(p.new))
	}
	out = bytes.Replace(out, []byte("// Code generated by generate.go. DO NOT EDIT.\n\n"), nil, 1)
	header := "// Code generated by fmt/internal/vendor from " + u.origin + "; DO NOT EDIT.\n\n"
	out, err = format.Source(append([]byte(header), out...))
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(u.to), 0o750); err != nil {
		return err
	}
	return os.WriteFile(u.to, out, 0o600)
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return line
}

func receiverType(fd *ast.FuncDecl) string {
	if fd.Recv == nil || len(fd.Recv.List) == 0 {
		return ""
	}
	t := fd.Recv.List[0].Type
	if s, ok := t.(*ast.StarExpr); ok {
		t = s.X
	}
	if id, ok := t.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}

func removeDecls(f *ast.File, names []string) {
	if len(names) == 0 {
		return
	}
	drop := func(n string) bool { return slices.Contains(names, n) }
	var keep []ast.Decl
	var gone []ast.Node
	for _, d := range f.Decls {
		switch x := d.(type) {
		case *ast.FuncDecl:
			if drop(x.Name.Name) && x.Recv == nil || drop(receiverType(x)) {
				gone = append(gone, withDoc(x, x.Doc))
				continue
			}
		case *ast.GenDecl:
			whole := withDoc(x, x.Doc)
			whole = span{whole.Pos(), whole.End()}
			x.Specs = slices.DeleteFunc(x.Specs, func(s ast.Spec) bool {
				if specDropped(s, drop) {
					gone = append(gone, specSpan(s))
					return true
				}
				return false
			})
			if len(x.Specs) == 0 {
				gone = append(gone, whole)
				continue
			}
		}
		keep = append(keep, d)
	}
	f.Decls = keep
	f.Comments = slices.DeleteFunc(f.Comments, func(cg *ast.CommentGroup) bool {
		for _, n := range gone {
			if cg.Pos() >= n.Pos() && cg.End() <= n.End() {
				return true
			}
		}
		return false
	})
}

type span struct{ pos, end token.Pos }

func (s span) Pos() token.Pos { return s.pos }
func (s span) End() token.Pos { return s.end }

func withDoc(n ast.Node, doc *ast.CommentGroup) ast.Node {
	if doc != nil {
		return span{doc.Pos(), n.End()}
	}
	return n
}

func specSpan(s ast.Spec) ast.Node {
	switch x := s.(type) {
	case *ast.TypeSpec:
		return withDoc(x, x.Doc)
	case *ast.ValueSpec:
		n := withDoc(x, x.Doc)
		if x.Comment != nil {
			return span{n.Pos(), x.Comment.End()}
		}
		return n
	}
	return s
}

func specDropped(s ast.Spec, drop func(string) bool) bool {
	switch x := s.(type) {
	case *ast.TypeSpec:
		return drop(x.Name.Name)
	case *ast.ValueSpec:
		for _, n := range x.Names {
			if drop(n.Name) {
				return true
			}
		}
	}
	return false
}

func removeFields(f *ast.File, fields map[string][]string) {
	for _, d := range f.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, s := range g.Specs {
			ts, ok := s.(*ast.TypeSpec)
			if !ok || fields[ts.Name.Name] == nil {
				continue
			}
			st, ok := ts.Type.(*ast.StructType)
			if !ok {
				continue
			}
			names := fields[ts.Name.Name]
			var gone []*ast.Field
			st.Fields.List = slices.DeleteFunc(st.Fields.List, func(fl *ast.Field) bool {
				if len(fl.Names) == 1 && slices.Contains(names, fl.Names[0].Name) {
					gone = append(gone, fl)
					return true
				}
				return false
			})
			f.Comments = slices.DeleteFunc(f.Comments, func(cg *ast.CommentGroup) bool {
				for _, fl := range gone {
					if cg == fl.Doc || cg == fl.Comment {
						return true
					}
				}
				return false
			})
		}
	}
}

func retarget(f *ast.File, printer bool) {
	retargets := map[string]string{"golang.org/x/tools/internal/stdlib": "stdlib"}
	if printer {
		retargets["go/printer"] = "goprinter"
	}
	for _, imp := range f.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		to, ok := retargets[p]
		if !ok {
			continue
		}
		imp.Path.Value = strconv.Quote(internalPath + to)
		if name := path.Base(p); imp.Name == nil && name != to {
			imp.Name = ast.NewIdent(name)
		}
	}
}

func pruneImports(f *ast.File) {
	used := map[string]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			if id, ok := sel.X.(*ast.Ident); ok {
				used[id.Name] = true
			}
		}
		return true
	})
	for _, d := range f.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok || g.Tok != token.IMPORT {
			continue
		}
		g.Specs = slices.DeleteFunc(g.Specs, func(s ast.Spec) bool {
			is := s.(*ast.ImportSpec)
			if is.Name != nil && (is.Name.Name == "_" || is.Name.Name == ".") {
				return false
			}
			name := importName(is)
			return !used[name]
		})
	}
	f.Imports = slices.DeleteFunc(f.Imports, func(is *ast.ImportSpec) bool {
		for _, d := range f.Decls {
			if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.IMPORT && slices.Contains(g.Specs, ast.Spec(is)) {
				return false
			}
		}
		return true
	})
}

func importName(is *ast.ImportSpec) string {
	if is.Name != nil {
		return is.Name.Name
	}
	p, err := strconv.Unquote(is.Path.Value)
	if err != nil {
		return ""
	}
	return p[strings.LastIndex(p, "/")+1:]
}
