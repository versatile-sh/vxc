package unparam

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/constant"
	"go/printer"
	"go/token"
	"go/types"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"

	"golang.org/x/tools/go/ssa"
)

type pkg struct {
	syntax []*ast.File
	types  *types.Package
	info   *types.Info
}

type issue struct {
	pos   token.Pos
	fname string
	msg   string
}

type checker struct {
	pkg      pkg
	prog     *ssa.Program
	exported bool

	issues []issue

	decls             map[string]*dirDecls
	parsed            map[string]*ast.File
	callByPos         map[token.Pos]*ast.CallExpr
	funcBodyByPos     map[token.Pos]*ast.BlockStmt
	typesImplementing map[*types.Named][]string
	linknamed         map[token.Pos]bool
	localCallSites    map[*ssa.Function][]ssa.CallInstruction
	signRequiredBy    map[*ssa.Function]string
	paramsRequiredBy  map[*ssa.Function]string
	resultsRequiredBy map[*ssa.Function]string
}

var errorType = types.Universe.Lookup("error").Type()

func generatedDoc(text string) bool {
	return strings.Contains(text, "Code generated") ||
		strings.Contains(text, "DO NOT EDIT")
}

func linknameDoc(doc *ast.CommentGroup) bool {
	if doc == nil {
		return false
	}
	for _, comment := range doc.List {
		if strings.HasPrefix(comment.Text, "//go:linkname ") {
			return true
		}
	}
	return false
}

func eqlConsts(c1, c2 *ssa.Const) bool {
	if c1 == nil || c2 == nil {
		return c1 == c2
	}
	if !types.Identical(c1.Type(), c2.Type()) {
		return false
	}
	if c1.Value == nil || c2.Value == nil {
		return c1.Value == c2.Value
	}
	return constant.Compare(c1.Value, token.EQL, c2.Value)
}

var stdSizes = types.SizesFor("gc", "amd64")

func (c *checker) check() []issue {
	c.decls = map[string]*dirDecls{}
	c.parsed = map[string]*ast.File{}
	for _, f := range c.pkg.syntax {
		c.parsed[c.prog.Fset.File(f.Pos()).Name()] = f
	}
	c.callByPos = make(map[token.Pos]*ast.CallExpr)
	c.funcBodyByPos = make(map[token.Pos]*ast.BlockStmt)
	c.typesImplementing = make(map[*types.Named][]string)
	c.linknamed = make(map[token.Pos]bool)

	genFiles := make(map[string]bool)
	for _, f := range c.pkg.syntax {
		if len(f.Comments) > 0 && generatedDoc(f.Comments[0].Text()) {
			fname := c.prog.Fset.Position(f.Pos()).Filename
			genFiles[fname] = true
		}
		ast.Inspect(f, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.ValueSpec:
				if len(node.Values) == 0 || node.Type == nil ||
					len(node.Names) != 1 || node.Names[0].Name != "_" {
					break
				}
				iface, ok := c.pkg.info.TypeOf(node.Type).Underlying().(*types.Interface)
				if !ok {
					break
				}
				valTyp := c.pkg.info.Types[node.Values[0]].Type
				c.addImplementing(findNamed(valTyp), iface)
			case *ast.CallExpr:
				c.callByPos[node.Lparen] = node
			case *ast.FuncDecl:
				c.funcBodyByPos[node.Name.Pos()] = node.Body
				if linknameDoc(node.Doc) {
					c.linknamed[node.Name.Pos()] = true
				}
			case *ast.FuncLit:
				c.funcBodyByPos[node.Pos()] = node.Body
			}
			return true
		})
	}
	allFuncs := c.allFunctions()

	var addSrcFunc func(fn *ssa.Function)
	addSrcFunc = func(fn *ssa.Function) {
		allFuncs[fn] = true
		for _, anon := range fn.AnonFuncs {
			addSrcFunc(anon)
		}
	}
	for _, def := range c.pkg.info.Defs {
		if def, ok := def.(*types.Func); ok {
			if fn := c.prog.FuncValue(def); fn != nil {
				addSrcFunc(fn)
			}
		}
	}

	freeVars := capturedFuncs(allFuncs)

	c.signRequiredBy = make(map[*ssa.Function]string)
	c.paramsRequiredBy = make(map[*ssa.Function]string)
	c.resultsRequiredBy = make(map[*ssa.Function]string)
	c.localCallSites = make(map[*ssa.Function][]ssa.CallInstruction)
	for curFunc := range allFuncs {
		if strings.HasPrefix(curFunc.Synthetic, "wrapper for func") {
			continue
		}
		for _, b := range curFunc.Blocks {
			for _, instr := range b.Instrs {
				c.scan(freeVars, instr)
			}
		}
	}

	for fn := range allFuncs {
		switch {
		case fn.Pkg == nil:
			continue
		case fn.Name() == "init":
			continue
		case len(fn.Blocks) == 0:
			continue
		}
		if fn.Pkg.Pkg != c.pkg.types {
			continue
		}
		if c.exported || fn.Pkg.Pkg.Name() == "main" {
		} else if strings.Contains(fn.Name(), "$") {
		} else if ast.IsExported(fn.Name()) {
			continue
		}
		fname := c.prog.Fset.Position(fn.Pos()).Filename
		if genFiles[fname] {
			continue
		}

		c.checkFunc(fn)
	}
	sort.Slice(c.issues, func(i, j int) bool {
		p1 := c.prog.Fset.Position(c.issues[i].pos)
		p2 := c.prog.Fset.Position(c.issues[j].pos)
		if p1.Filename == p2.Filename {
			return p1.Offset < p2.Offset
		}
		return p1.Filename < p2.Filename
	})
	return c.issues
}

func (c *checker) scan(freeVars map[ssa.Value]*ssa.Function, instr ssa.Instruction) {
	if instr, ok := instr.(ssa.CallInstruction); ok {
		if fn := findFunction(freeVars, instr.Common().Value); fn != nil {
			c.localCallSites[fn] = append(c.localCallSites[fn], instr)
		}
		fn := receivesExtractedArgs(freeVars, instr)
		if fn != nil {
			c.paramsRequiredBy[fn] = "forwarded call"
		}
		for _, arg := range instr.Common().Args {
			if fn := findFunction(freeVars, arg); fn != nil {
				c.signRequiredBy[fn] = "call"
			}
		}
	}
	switch instr := instr.(type) {
	case *ssa.Phi:
		for _, val := range instr.Edges {
			if fn := findFunction(freeVars, val); fn != nil {
				c.signRequiredBy[fn] = "phi"
			}
		}
	case *ssa.Return:
		results := returnValues(instr)
		for _, val := range results {
			if fn := findFunction(freeVars, val); fn != nil {
				c.signRequiredBy[fn] = "result"
			}
		}
		if call := callExtract(instr, results); call != nil {
			if fn := findFunction(freeVars, call.Call.Value); fn != nil {
				c.resultsRequiredBy[fn] = "return"
			}
		}
	case *ssa.Store:
		fn := findFunction(freeVars, instr.Val)
		if fn == nil || fn == freeVars[instr.Addr] {
			return
		}
		as := "pointer"
		switch instr.Addr.(type) {
		case *ssa.FieldAddr:
			as = "field"
		case *ssa.IndexAddr:
			as = "element"
		case *ssa.Global:
			as = "global"
		case *ssa.Alloc, *ssa.FreeVar:
			as = "local variable"
		}
		c.signRequiredBy[fn] = as
	case *ssa.MapUpdate:
		if fn := findFunction(freeVars, instr.Value); fn != nil {
			c.signRequiredBy[fn] = "map value"
		}
	case *ssa.Send:
		if fn := findFunction(freeVars, instr.X); fn != nil {
			c.signRequiredBy[fn] = "channel send"
		}
	case *ssa.Select:
		for _, state := range instr.States {
			if state.Dir != types.SendOnly {
				continue
			}
			if fn := findFunction(freeVars, state.Send); fn != nil {
				c.signRequiredBy[fn] = "channel send"
			}
		}
	case *ssa.MakeInterface:
		iface := instr.Type().Underlying().(*types.Interface)
		c.addImplementing(findNamed(instr.X.Type()), iface)

		if fn := findFunction(freeVars, instr.X); fn != nil {
			c.signRequiredBy[fn] = "interface"
		}
	case *ssa.ChangeType:
		if fn := findFunction(freeVars, instr.X); fn != nil {
			c.signRequiredBy[fn] = "type conversion"
		}
	}
}

func (c *checker) addImplementing(named *types.Named, iface *types.Interface) {
	if named == nil || iface == nil {
		return
	}
	list := c.typesImplementing[named]
	for method := range iface.Methods() {
		name := method.Name()
		if !slices.Contains(list, name) {
			list = append(list, name)
		}
	}
	c.typesImplementing[named] = list
}

func findNamed(typ types.Type) *types.Named {
	switch typ := types.Unalias(typ).(type) {
	case *types.Pointer:
		return findNamed(typ.Elem())
	case *types.Named:
		return typ.Origin()
	}
	return nil
}

func capturedFuncs(allFuncs map[*ssa.Function]bool) map[ssa.Value]*ssa.Function {
	bindings := make(map[*ssa.FreeVar]ssa.Value)
	for fn := range allFuncs {
		for _, b := range fn.Blocks {
			for _, instr := range b.Instrs {
				instr, ok := instr.(*ssa.MakeClosure)
				if !ok {
					continue
				}
				for i, fv := range instr.Fn.(*ssa.Function).FreeVars {
					if ptr, ok := fv.Type().(*types.Pointer); ok {
						if _, ok := ptr.Elem().Underlying().(*types.Signature); ok {
							bindings[fv] = instr.Bindings[i]
						}
					}
				}
			}
		}
	}
	freeVars := make(map[*ssa.Alloc][]ssa.Value)
	for fv := range bindings {
		var val ssa.Value = fv
		for outer, ok := val.(*ssa.FreeVar); ok; outer, ok = val.(*ssa.FreeVar) {
			val = bindings[outer]
		}
		if alloc, ok := val.(*ssa.Alloc); ok {
			if freeVars[alloc] == nil {
				freeVars[alloc] = []ssa.Value{alloc}
			}
			freeVars[alloc] = append(freeVars[alloc], fv)
		}
	}
	funcs := make(map[ssa.Value]*ssa.Function)
	for resolved := true; resolved; {
		resolved = false
	allocs:
		for alloc, vals := range freeVars {
			if funcs[alloc] != nil {
				continue
			}
			var fn *ssa.Function
			for _, val := range vals {
				for _, ref := range *val.Referrers() {
					switch ref := ref.(type) {
					case *ssa.UnOp, *ssa.MakeClosure, *ssa.DebugRef:
						continue
					case *ssa.Store:
						if ref.Addr != val {
							break
						}
						if _, ok := ref.Val.(*ssa.Const); ok {
							continue
						}
						if f := findFunction(funcs, ref.Val); f != nil && (fn == nil || f == fn) {
							fn = f
							continue
						}
					}
					continue allocs
				}
			}
			if fn != nil {
				for _, val := range vals {
					funcs[val] = fn
				}
				resolved = true
			}
		}
	}
	return funcs
}

func paramArgs(call *ssa.CallCommon, fn *ssa.Function) []ssa.Value {
	if fn.Signature.Recv() != nil && len(call.Args) > fn.Signature.Params().Len() {
		return call.Args[1:]
	}
	return call.Args
}

func findFunction(freeVars map[ssa.Value]*ssa.Function, value ssa.Value) *ssa.Function {
	switch value := value.(type) {
	case *ssa.Function:
		name := value.Name()
		if strings.HasSuffix(name, "$thunk") || strings.HasSuffix(name, "$bound") {
			for _, instr := range value.Blocks[0].Instrs {
				call, ok := instr.(*ssa.Call)
				if !ok {
					continue
				}
				if callee := call.Call.StaticCallee(); callee != nil {
					return callee
				}
			}
			return nil
		}
		return value
	case *ssa.MakeClosure:
		return findFunction(freeVars, value.Fn)
	case *ssa.UnOp:
		if value.Op != token.MUL {
			break
		}
		return freeVars[value.X]
	}
	return nil
}

func (c *checker) addIssue(fn *ssa.Function, pos token.Pos, format string, args ...any) {
	c.issues = append(c.issues, issue{
		pos:   pos,
		fname: fn.RelString(fn.Package().Pkg),
		msg:   fmt.Sprintf(format, args...),
	})
}

func constValueString(cnst *ssa.Const) string {
	if cnst.Value == nil {
		return "nil"
	}
	return cnst.Value.String()
}

func (c *checker) checkFunc(fn *ssa.Function) {
	if dummyImpl(fn.Blocks[0]) {
		return
	}
	if by := c.signRequiredBy[fn]; by != "" {
		return
	}
	if c.linknamed[fn.Pos()] {
		return
	}
	if recv := fn.Signature.Recv(); recv != nil {
		named := findNamed(recv.Type())
		if slices.Contains(c.typesImplementing[named], fn.Name()) {
			return
		}
	}
	if c.multipleImpls(fn) {
		return
	}
	paramsBy := c.paramsRequiredBy[fn]
	resultsBy := c.resultsRequiredBy[fn]
	callSites := c.localCallSites[fn]

	results := fn.Signature.Results()
	sameConsts := make([]*ssa.Const, results.Len())
	numRets := 0
	allRetsExtracting := true
	for _, block := range fn.Blocks {
		if resultsBy != "" {
			continue
		}
		last := block.Instrs[len(block.Instrs)-1]
		ret, ok := last.(*ssa.Return)
		if !ok {
			continue
		}
		for i, val := range ret.Results {
			if _, ok := val.(*ssa.Extract); !ok {
				allRetsExtracting = false
			}
			cnst := constValue(val)
			if numRets == 0 {
				sameConsts[i] = cnst
			} else if !eqlConsts(sameConsts[i], cnst) {
				sameConsts[i] = nil
			}
		}
		numRets++
	}
	for i, cnst := range sameConsts {
		if cnst == nil {
			continue
		}
		if cnst.Value != nil && numRets == 1 {
			continue
		}
		res := results.At(i)
		name := paramDesc(i, res)
		c.addIssue(fn, res.Pos(), "result %s is always %s", name, constValueString(cnst))
	}

resLoop:
	for i := 0; i < results.Len(); i++ {
		if resultsBy != "" {
			continue
		}
		if allRetsExtracting {
			continue
		}
		res := results.At(i)
		if types.Unalias(res.Type()) == errorType {
			continue
		}
		count := 0
		for _, site := range callSites {
			val := site.Value()
			if val == nil {
				count++
				continue
			}
			for _, instr := range *val.Referrers() {
				extract, ok := instr.(*ssa.Extract)
				if !ok {
					continue resLoop
				}
				if extract.Index != i {
					continue
				}
				if len(*extract.Referrers()) > 0 {
					continue resLoop
				}
			}
			count++
		}
		if count < 2 {
			continue
		}
		name := paramDesc(i, res)
		c.addIssue(fn, res.Pos(), "result %s is never used", name)
	}

	for i, par := range fn.Params {
		if paramsBy != "" {
			continue
		}
		if i == 0 && fn.Signature.Recv() != nil {
			continue
		}
		if name := par.Object().Name(); name == "" || name[0] == '_' {
			continue
		}
		t := par.Type()
		if !containsTypeParam(t) && stdSizes.Sizeof(t) == 0 {
			continue
		}
		reason := "is unused"
		constStr := c.alwaysReceivedConst(callSites, par, i)
		if constStr != "" {
			reason = fmt.Sprintf("always receives %s", constStr)
		} else if c.anyRealUse(par, i) {
			continue
		}
		c.addIssue(fn, par.Pos(), "%s %s", par.Name(), reason)
	}
}

func containsTypeParam(t types.Type) bool {
	switch t := types.Unalias(t).(type) {
	case *types.TypeParam, *types.Union:
		return true
	case *types.Struct:
		nf := t.NumFields()
		for i := range nf {
			if containsTypeParam(t.Field(i).Type()) {
				return true
			}
		}
	case *types.Array:
		return containsTypeParam(t.Elem())
	case *types.Named:
		return containsTypeParam(t.Underlying())
	}
	return false
}

func nodeStr(node ast.Node) string {
	var buf bytes.Buffer
	fset := token.NewFileSet()
	if err := printer.Fprint(&buf, fset, node); err != nil {
		panic(err)
	}
	return buf.String()
}

func (c *checker) alwaysReceivedConst(callSites []ssa.CallInstruction, par *ssa.Parameter, pos int) string {
	if len(callSites) < 4 {
		return ""
	}
	fn := par.Parent()
	if ast.IsExported(fn.Name()) {
		return ""
	}
	if fn.Signature.Recv() != nil {
		pos--
	}
	var seen *ssa.Const
	seenOrig := ""
	for _, site := range callSites {
		call := site.Common()
		cnst := constValue(paramArgs(call, fn)[pos])
		if cnst == nil {
			return ""
		}
		origArg := ""
		origCall := c.callByPos[call.Pos()]
		if pos < len(origCall.Args) {
			origArg = nodeStr(origCall.Args[pos])
		}
		if seen == nil {
			seen = cnst
			seenOrig = origArg
		} else if !eqlConsts(seen, cnst) {
			return ""
		} else if origArg != seenOrig {
			seenOrig = ""
		}
	}
	seenStr := constValueString(seen)
	if seenOrig != "" && seenStr != seenOrig {
		return fmt.Sprintf("%s (%s)", seenOrig, seenStr)
	}
	return seenStr
}

func constValue(value ssa.Value) *ssa.Const {
	switch x := value.(type) {
	case *ssa.Const:
		return x
	case *ssa.MakeInterface:
		return constValue(x.X)
	}
	return nil
}

func (c *checker) anyRealUse(par *ssa.Parameter, pos int) bool {
	refs := *par.Referrers()
	if len(refs) == 0 {
		body := c.funcBodyByPos[par.Parent().Pos()]
		found := false
		ast.Inspect(body, func(node ast.Node) bool {
			if found {
				return false
			}
			asgn, ok := node.(*ast.AssignStmt)
			if !ok || asgn.Tok != token.ASSIGN || len(asgn.Lhs) != 1 || len(asgn.Rhs) != 1 {
				return true
			}
			if left, ok := asgn.Lhs[0].(*ast.Ident); !ok || left.Name != "_" {
				return true
			}
			if right, ok := asgn.Rhs[0].(*ast.Ident); ok {
				obj := c.pkg.info.Uses[right]
				if obj != nil && obj.Pos() == par.Pos() {
					found = true
				}
			}
			return true
		})
		return found
	}
refLoop:
	for _, ref := range refs {
		switch x := ref.(type) {
		case *ssa.Call:
			if x.Call.Value != par.Parent() {
				return true
			}
			for i, arg := range x.Call.Args {
				if arg != par {
					continue
				}
				if i == pos {
					continue refLoop
				}
			}
			return true
		case *ssa.Store:
			if insertedStore(x) {
				continue
			}
			return true
		default:
			return true
		}
	}
	return false
}

func insertedStore(instr ssa.Instruction) bool {
	if instr.Pos() != token.NoPos {
		return false
	}
	store, ok := instr.(*ssa.Store)
	if !ok {
		return false
	}
	alloc, ok := store.Addr.(*ssa.Alloc)
	return ok && len(*alloc.Referrers()) == 1
}

var harmlessCall = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`(?i)\b(log(ger)?|errors)\b|\bf?print|errorf?$`) })

func dummyImpl(blk *ssa.BasicBlock) bool {
	var ops [8]*ssa.Value
	for _, instr := range blk.Instrs {
		if insertedStore(instr) {
			continue
		}
		for _, val := range instr.Operands(ops[:0]) {
			switch x := (*val).(type) {
			case nil, *ssa.Const, *ssa.ChangeType, *ssa.Alloc,
				*ssa.MakeInterface, *ssa.MakeMap,
				*ssa.Function, *ssa.Global,
				*ssa.IndexAddr, *ssa.Slice,
				*ssa.UnOp, *ssa.Parameter:
			case *ssa.Call:
				if harmlessCall().MatchString(x.Call.Value.String()) {
					continue
				}
			default:
				return false
			}
		}
		switch x := instr.(type) {
		case *ssa.Alloc, *ssa.Store, *ssa.UnOp, *ssa.BinOp,
			*ssa.MakeInterface, *ssa.MakeMap, *ssa.Extract,
			*ssa.IndexAddr, *ssa.FieldAddr, *ssa.Slice,
			*ssa.Lookup, *ssa.ChangeType, *ssa.TypeAssert,
			*ssa.Convert, *ssa.ChangeInterface:
		case *ssa.Return, *ssa.Panic:
			return true
		case *ssa.Call:
			if harmlessCall().MatchString(x.Call.Value.String()) {
				continue
			}
			return x.Call.Value.Name() == "throw"
		default:
			return false
		}
	}
	return false
}

func recvPrefix(recv *ast.FieldList) string {
	if recv == nil {
		return ""
	}
	expr := recv.List[0].Type
	for {
		star, ok := expr.(*ast.StarExpr)
		if !ok {
			break
		}
		expr = star.X
	}

	return identName(expr)
}

func identName(expr ast.Expr) string {
	switch expr := expr.(type) {
	case *ast.Ident:
		return expr.Name + "."
	case *ast.IndexExpr:
		return identName(expr.X)
	case *ast.ParenExpr:
		return identName(expr.X)
	case *ast.IndexListExpr:
		return identName(expr.X)
	default:
		panic(fmt.Sprintf("unexpected receiver AST node: %T", expr))
	}
}

func (c *checker) multipleImpls(fn *ssa.Function) bool {
	if fn.Parent() != nil {
		return false
	}
	path := c.prog.Fset.Position(fn.Pos()).Filename
	name := fn.Name()
	if recv := fn.Signature.Recv(); recv != nil {
		named := findNamed(recv.Type())
		name = named.Obj().Name() + "." + name
	}
	return multiplyDeclared(c.decls, c.parsed, filepath.Dir(path), c.pkg.types.Name(), name)
}

func receivesExtractedArgs(freeVars map[ssa.Value]*ssa.Function, call ssa.CallInstruction) *ssa.Function {
	comm := call.Common()
	callee := findFunction(freeVars, comm.Value)
	if callee == nil {
		return nil
	}
	if callee.Signature.Params().Len() < 2 {
		return nil
	}
	if c := callExtract(call, paramArgs(comm, callee)); c != nil {
		return callee
	}
	return nil
}

func returnValues(ret *ssa.Return) []ssa.Value {
	var results []ssa.Value
	for i, val := range ret.Results {
		if stored := storedValue(ret.Block(), val); stored != nil {
			if results == nil {
				results = slices.Clone(ret.Results)
			}
			results[i] = stored
		}
	}
	if results == nil {
		return ret.Results
	}
	return results
}

func storedValue(block *ssa.BasicBlock, val ssa.Value) ssa.Value {
	load, ok := val.(*ssa.UnOp)
	if !ok || load.Op != token.MUL {
		return nil
	}
	alloc, ok := load.X.(*ssa.Alloc)
	if !ok {
		return nil
	}
	var stored ssa.Value
	for _, instr := range block.Instrs {
		if store, ok := instr.(*ssa.Store); ok && store.Addr == alloc {
			stored = store.Val
		}
	}
	return stored
}

func callExtract(parent ssa.Instruction, values []ssa.Value) *ssa.Call {
	if len(values) == 1 {
		if call, ok := values[0].(*ssa.Call); ok {
			return call
		}
	}
	var prev *ssa.Call
	for i, val := range values {
		ext, ok := val.(*ssa.Extract)
		if !ok {
			return nil
		}
		if ext.Index != i {
			return nil
		}
		call, ok := ext.Tuple.(*ssa.Call)
		if !ok {
			return nil
		}
		if prev == nil {
			prev = call
		} else if prev != call {
			return nil
		}
	}
	if prev == nil {
		return nil
	}
	if prev.Call.Signature().Results().Len() != len(values) {
		return nil
	}
	if prev.Pos() < parent.Pos() {
		return nil
	}
	return prev
}

func paramDesc(i int, v *types.Var) string {
	name := v.Name()
	if name != "" && name != "_" {
		return name
	}
	return fmt.Sprintf("%d (%s)", i, v.Type().String())
}
