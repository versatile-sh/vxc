package syntax

import (
	"go/token"

	"github.com/versatile-sh/vxc/parser/ast"
	"github.com/versatile-sh/vxc/parser/scan"
)

type rejected struct{}

type shape uint8

const (
	shapeNone shape = iota
	shapeOther
	shapeIdent
	shapeSelector
	shapeIndex
	shapeArray
	shapeStruct
	shapeMap
	shapeChan
	shapeCall
	shapeGuard
	shapeParen shape = 0x80
)

type stmtKind uint8

const (
	stmtOther stmtKind = iota
	stmtExpr
	stmtGuardExpr
	stmtGuardDefine
	stmtGuardAssign
	stmtLabeled
	stmtRange
)

type simpleMode uint8

const (
	basicStmt simpleMode = iota
	labelStmt
	rangeStmt
)

var precedence = func() (t [256]int8) {
	for k := range t {
		t[k] = int8(token.Token(k).Precedence())
	}
	return
}()

var (
	simpleStart = set(scan.Ident, scan.Int, scan.Float, scan.Imag, scan.Char, scan.String, scan.Func, scan.Lparen,
		scan.Lbrack, scan.Struct, scan.Map, scan.Chan, scan.Interface, scan.Add, scan.Sub, scan.Mul, scan.And, scan.Xor,
		scan.Arrow, scan.Not)
	unaryOps   = set(scan.Add, scan.Sub, scan.Not, scan.Xor, scan.And, scan.Tilde)
	operandEnd = set(scan.Comma, scan.Colon, scan.Rparen, scan.Rbrack, scan.Rbrace, scan.Semicolon, scan.AutoSemi)
	prefixOps  = set(scan.Add, scan.Sub, scan.Not, scan.Xor, scan.And, scan.Tilde, scan.Mul, scan.Arrow)
	literals   = set(scan.Int, scan.Float, scan.Imag, scan.Char, scan.String)
	typeStart  = set(scan.Ident, scan.Mul, scan.Arrow, scan.Func, scan.Chan, scan.Map, scan.Struct, scan.Interface, scan.Lparen)
)

type recognizer struct {
	kinds   []scan.Kind
	i       uint32
	tok     scan.Kind
	exprLev int
	nest    int
	inRHS   bool
}

// Recognize reports whether the lazy bodies ids are valid by go/parser's grammar, building no nodes. False is not a
// verdict: go/parser may accept the body, so the caller parses it to know.
func (p *Parser) Recognize(ids []ast.NodeID) bool {
	for _, id := range ids {
		if !p.recognizeBody(id) {
			return false
		}
	}
	return true
}

// CheckBodies parses the lazy bodies ids the way ParseBodies does, except that a body the recognizer proves valid is not
// parsed: it returns go/parser's first error in the first body that has one.
func (p *Parser) CheckBodies(ids []ast.NodeID) error {
	for _, id := range ids {
		if p.recognizeBody(id) {
			continue
		}
		if err := p.ParseBody(id); err != nil {
			return err
		}
	}
	return nil
}

func (p *Parser) recognizeBody(id ast.NodeID) bool {
	b := p.f.BlockStmt(id)
	open := b.Tok()
	closing := p.f.Match[open]
	for _, e := range p.scanErrs {
		if uint32(e.Token) >= open && uint32(e.Token) <= closing {
			return false
		}
	}
	return p.rc.body(p.kinds, open, closing, b.Lazy()&2 != 0)
}

func (r *recognizer) body(kinds []scan.Kind, open, closing uint32, inRHS bool) (ok bool) {
	defer func() {
		if v := recover(); v != nil {
			if _, is := v.(rejected); !is {
				panic(v)
			}
			ok = false
		}
	}()
	r.kinds, r.i, r.tok, r.exprLev, r.nest, r.inRHS = kinds, open, scan.Lbrace, 0, 0, inRHS
	r.step()
	r.stmts()
	return r.tok == scan.Rbrace && r.i == closing
}

func (r *recognizer) reject() { panic(rejected{}) }

func (r *recognizer) enter() {
	r.nest++
	if r.nest > maxNestLev {
		r.reject()
	}
}

func (r *recognizer) step() {
	if r.tok == scan.EOF {
		r.reject()
	}
	t := r.i + 1
	for r.kinds[t] == scan.Comment {
		t++
	}
	r.i, r.tok = t, r.kinds[t]
}

func (r *recognizer) want(k scan.Kind) {
	if r.tok != k {
		r.reject()
	}
	r.step()
}

func (r *recognizer) ident() {
	r.want(scan.Ident)
}

func (r *recognizer) semi() bool { return r.tok == scan.Semicolon || r.tok == scan.AutoSemi }

func (r *recognizer) wantSemi() {
	switch r.tok {
	case scan.Rparen, scan.Rbrace:
	case scan.Semicolon, scan.AutoSemi:
		r.step()
	default:
		r.reject()
	}
}

func (r *recognizer) atComma(follow scan.Kind) bool {
	if r.tok == scan.Comma {
		return true
	}
	if r.tok != follow {
		r.reject()
	}
	return false
}

func (r *recognizer) block() {
	r.want(scan.Lbrace)
	r.stmts()
	r.want(scan.Rbrace)
}

func (r *recognizer) stmts() {
	for r.tok != scan.Case && r.tok != scan.Default && r.tok != scan.Rbrace && r.tok != scan.EOF {
		r.stmt()
	}
}

func (r *recognizer) stmt() {
	r.enter()
	r.dispatch()
	r.nest--
}

func (r *recognizer) dispatch() {
	switch {
	case r.tok == scan.Const || r.tok == scan.Type || r.tok == scan.Var:
		r.genDecl()
	case simpleStart[r.tok]:
		if r.simple(labelStmt) != stmtLabeled {
			r.wantSemi()
		}
	case r.tok == scan.Go || r.tok == scan.Defer:
		r.step()
		if r.rhs() != shapeCall {
			r.reject()
		}
		r.wantSemi()
	case r.tok == scan.Return:
		r.step()
		if !r.semi() && r.tok != scan.Rbrace {
			r.list(true)
		}
		r.wantSemi()
	case r.tok == scan.Break || r.tok == scan.Continue || r.tok == scan.Goto || r.tok == scan.Fallthrough:
		r.branch()
	case r.tok == scan.Lbrace:
		r.block()
		r.wantSemi()
	case r.tok == scan.If:
		r.ifStmt()
	case r.tok == scan.Switch:
		r.switchStmt()
	case r.tok == scan.Select:
		r.selectStmt()
	case r.tok == scan.For:
		r.forStmt()
	case r.semi():
		r.step()
	case r.tok == scan.Rbrace:
	default:
		r.reject()
	}
}

func (r *recognizer) branch() {
	keyword := r.tok
	r.step()
	if keyword == scan.Goto || (keyword == scan.Continue || keyword == scan.Break) && r.tok == scan.Ident {
		r.ident()
	}
	r.wantSemi()
}

func (r *recognizer) ifStmt() {
	r.enter()
	r.ifClauses()
	r.nest--
}

func (r *recognizer) ifClauses() {
	r.step()
	r.ifHeader()
	r.block()
	if r.tok != scan.Else {
		r.wantSemi()
		return
	}
	r.step()
	switch r.tok {
	case scan.If:
		r.ifStmt()
	case scan.Lbrace:
		r.block()
		r.wantSemi()
	default:
		r.reject()
	}
}

func (r *recognizer) ifHeader() {
	if r.tok == scan.Lbrace {
		r.reject()
	}
	prev := r.exprLev
	r.exprLev = -1
	var cond stmtKind
	parsed := false
	if !r.semi() {
		if r.tok == scan.Var {
			r.reject()
		}
		cond, parsed = r.simple(basicStmt), true
	}
	if r.tok != scan.Lbrace {
		if !r.semi() {
			r.reject()
		}
		r.step()
		parsed = false
		if r.tok != scan.Lbrace {
			cond, parsed = r.simple(basicStmt), true
		}
	}
	if !parsed || cond != stmtExpr && cond != stmtGuardExpr {
		r.reject()
	}
	r.exprLev = prev
}

func (r *recognizer) switchStmt() {
	r.step()
	var tag stmtKind
	parsed := false
	if r.tok != scan.Lbrace {
		prev := r.exprLev
		r.exprLev = -1
		if !r.semi() {
			tag, parsed = r.simple(basicStmt), true
		}
		if r.semi() {
			r.step()
			parsed = false
			if r.tok != scan.Lbrace {
				tag, parsed = r.simple(basicStmt), true
			}
		}
		r.exprLev = prev
	}
	if parsed && tag != stmtGuardExpr && tag != stmtGuardDefine && tag != stmtExpr {
		r.reject()
	}
	r.want(scan.Lbrace)
	for r.tok == scan.Case || r.tok == scan.Default {
		r.caseClause()
	}
	r.want(scan.Rbrace)
	r.wantSemi()
}

func (r *recognizer) caseClause() {
	if r.tok == scan.Case {
		r.step()
		r.list(true)
	} else {
		r.want(scan.Default)
	}
	r.want(scan.Colon)
	r.stmts()
}

func (r *recognizer) selectStmt() {
	r.step()
	r.want(scan.Lbrace)
	for r.tok == scan.Case || r.tok == scan.Default {
		r.commClause()
	}
	r.want(scan.Rbrace)
	r.wantSemi()
}

func (r *recognizer) commClause() {
	if r.tok == scan.Case {
		r.step()
		n, _ := r.list(false)
		switch r.tok {
		case scan.Arrow:
			if n > 1 {
				r.reject()
			}
			r.step()
			r.rhs()
		case scan.Assign, scan.Define:
			if n > 2 {
				r.reject()
			}
			r.step()
			r.rhs()
		default:
			if n > 1 {
				r.reject()
			}
		}
	} else {
		r.want(scan.Default)
	}
	r.want(scan.Colon)
	r.stmts()
}

func (r *recognizer) forStmt() {
	r.step()
	ranged := false
	var cond stmtKind
	parsed := false
	if r.tok != scan.Lbrace {
		prev := r.exprLev
		r.exprLev = -1
		if !r.semi() {
			if r.tok == scan.Range {
				r.step()
				r.rhs()
				ranged = true
			} else {
				cond, parsed = r.simple(rangeStmt), true
				ranged = cond == stmtRange
			}
		}
		if !ranged && r.semi() {
			r.step()
			parsed = false
			if !r.semi() {
				cond, parsed = r.simple(basicStmt), true
			}
			r.wantSemi()
			if r.tok != scan.Lbrace {
				r.simple(basicStmt)
			}
		}
		r.exprLev = prev
	}
	r.block()
	r.wantSemi()
	if !ranged && parsed && cond != stmtExpr && cond != stmtGuardExpr {
		r.reject()
	}
}

func (r *recognizer) simple(mode simpleMode) stmtKind {
	n, first := r.list(false)
	if assignOps[r.tok] {
		op := r.tok
		r.step()
		if mode == rangeStmt && r.tok == scan.Range && (op == scan.Define || op == scan.Assign) {
			if n > 2 {
				r.reject()
			}
			r.step()
			r.rhs()
			return stmtRange
		}
		rn, rfirst := r.list(true)
		if n == 1 && rn == 1 && rfirst == shapeGuard {
			switch op {
			case scan.Assign:
				return stmtGuardAssign
			case scan.Define:
				return stmtGuardDefine
			}
		}
		return stmtOther
	}
	if n > 1 {
		r.reject()
	}
	switch r.tok {
	case scan.Colon:
		if mode != labelStmt || first != shapeIdent {
			r.reject()
		}
		r.step()
		r.stmt()
		return stmtLabeled
	case scan.Arrow:
		r.step()
		r.rhs()
		return stmtOther
	case scan.Inc, scan.Dec:
		r.step()
		return stmtOther
	}
	if first == shapeGuard {
		return stmtGuardExpr
	}
	return stmtExpr
}

func (r *recognizer) genDecl() {
	keyword := r.tok
	r.step()
	if r.tok != scan.Lparen {
		r.spec(keyword)
		return
	}
	r.step()
	for r.tok != scan.Rparen && r.tok != scan.EOF {
		r.spec(keyword)
	}
	r.want(scan.Rparen)
	r.wantSemi()
}

func (r *recognizer) spec(keyword scan.Kind) {
	r.ident()
	if keyword == scan.Type {
		if r.tok == scan.Lbrack {
			r.reject()
		}
		if r.tok == scan.Assign {
			r.step()
		}
		r.typ()
		r.wantSemi()
		return
	}
	for r.tok == scan.Comma {
		r.step()
		r.ident()
	}
	if keyword == scan.Const {
		if r.tok != scan.EOF && !r.semi() && r.tok != scan.Rparen {
			r.tryType()
			if r.tok == scan.Assign {
				r.step()
				r.list(true)
			}
		}
	} else {
		if r.tok != scan.Assign {
			r.typ()
		}
		if r.tok == scan.Assign {
			r.step()
			r.list(true)
		}
	}
	r.wantSemi()
}

func (r *recognizer) list(inRHS bool) (int, shape) {
	old := r.inRHS
	r.inRHS = inRHS
	first := r.expr()
	n := 1
	for r.tok == scan.Comma {
		r.step()
		r.expr()
		n++
	}
	r.inRHS = old
	return n, first
}

func (r *recognizer) rhs() shape {
	old := r.inRHS
	r.inRHS = true
	x := r.expr()
	r.inRHS = old
	return x
}

func (r *recognizer) expr() shape { return r.binary(token.LowestPrec + 1) }

func (r *recognizer) binary(prec1 int) shape {
	if r.tok == scan.Ident || literals[r.tok] {
		if x, ok := r.atom(); ok {
			return x
		}
	}
	var x shape
	if prefixOps[r.tok] {
		x = r.unary()
	} else {
		r.enter()
		x = r.primary()
		r.nest--
	}
	n := 0
	for {
		r.enter()
		n++
		if r.inRHS && r.tok == scan.Assign {
			r.reject()
		}
		prec := int(precedence[r.tok])
		if prec < prec1 {
			r.nest -= n
			return x
		}
		r.step()
		r.binary(prec + 1)
		x = shapeOther
	}
}

func (r *recognizer) atom() (shape, bool) {
	t := r.i + 1
	for r.kinds[t] == scan.Comment {
		t++
	}
	if !operandEnd[r.kinds[t]] || r.nest+2 > maxNestLev {
		return shapeNone, false
	}
	x := shapeOther
	if r.tok == scan.Ident {
		x = shapeIdent
	}
	r.i, r.tok = t, r.kinds[t]
	return x, true
}

func (r *recognizer) unary() shape {
	depth, arrow := 0, false
	for {
		r.enter()
		depth++
		switch {
		case unaryOps[r.tok] || r.tok == scan.Mul:
			arrow = false
		case r.tok == scan.Arrow:
			arrow = true
		default:
			x := r.primary()
			if arrow && x == shapeChan {
				r.reject()
			}
			r.nest -= depth
			if depth > 1 {
				return shapeOther
			}
			return x
		}
		r.step()
	}
}

func (r *recognizer) primary() shape {
	var x shape
	if r.tok == scan.Ident {
		r.step()
		x = shapeIdent
	} else {
		x = r.operand()
	}
	n := 0
	for {
		r.enter()
		n++
		switch r.tok {
		case scan.Period:
			r.step()
			switch r.tok {
			case scan.Ident:
				r.step()
				x = shapeSelector
			case scan.Lparen:
				x = r.typeAssertion()
			default:
				r.reject()
			}
		case scan.Lbrack:
			x = r.indexOrSlice()
		case scan.Lparen:
			r.call()
			x = shapeCall
		case scan.Lbrace:
			t := x &^ shapeParen
			switch t {
			case shapeIdent, shapeSelector, shapeIndex:
				if r.exprLev < 0 {
					r.nest -= n
					return x
				}
			case shapeArray, shapeStruct, shapeMap:
			default:
				r.nest -= n
				return x
			}
			if t != x {
				r.reject()
			}
			r.literalValue()
			x = shapeOther
		default:
			r.nest -= n
			return x
		}
	}
}

func (r *recognizer) operand() shape {
	switch {
	case r.tok == scan.Ident:
		r.step()
		return shapeIdent
	case literals[r.tok]:
		r.step()
		return shapeOther
	case r.tok == scan.Lparen:
		r.step()
		r.exprLev++
		x := r.rhs()
		r.exprLev--
		r.want(scan.Rparen)
		return x | shapeParen
	case r.tok == scan.Func:
		r.funcType()
		if r.tok == scan.Lbrace {
			r.exprLev++
			r.block()
			r.exprLev--
		}
		return shapeOther
	}
	if t := r.tryType(); t != shapeNone {
		return t
	}
	r.reject()
	return shapeNone
}

func (r *recognizer) typeAssertion() shape {
	r.want(scan.Lparen)
	guard := r.tok == scan.Type
	if guard {
		r.step()
	} else {
		r.typ()
	}
	r.want(scan.Rparen)
	if guard {
		return shapeGuard
	}
	return shapeOther
}

func (r *recognizer) indexOrSlice() shape {
	r.want(scan.Lbrack)
	if r.tok == scan.Rbrack {
		r.reject()
	}
	r.exprLev++
	var have [3]bool
	if r.tok != scan.Colon {
		r.rhs()
		have[0] = true
	}
	colons := 0
	switch r.tok {
	case scan.Colon:
		for r.tok == scan.Colon && colons < 2 {
			colons++
			r.step()
			if r.tok != scan.Colon && r.tok != scan.Rbrack && r.tok != scan.EOF {
				r.rhs()
				have[colons] = true
			}
		}
	case scan.Comma:
		for r.tok == scan.Comma {
			r.step()
			if r.tok != scan.Rbrack && r.tok != scan.EOF {
				r.typ()
			}
		}
	}
	r.exprLev--
	r.want(scan.Rbrack)
	if colons == 0 {
		return shapeIndex
	}
	if colons == 2 && (!have[1] || !have[2]) {
		r.reject()
	}
	return shapeOther
}

func (r *recognizer) call() {
	r.want(scan.Lparen)
	r.exprLev++
	ellipsis := false
	for r.tok != scan.Rparen && r.tok != scan.EOF && !ellipsis {
		r.rhs()
		if r.tok == scan.Ellipsis {
			ellipsis = true
			r.step()
		}
		if !r.atComma(scan.Rparen) {
			break
		}
		r.step()
	}
	r.exprLev--
	r.want(scan.Rparen)
}

func (r *recognizer) literalValue() {
	r.enter()
	r.want(scan.Lbrace)
	r.exprLev++
	for r.tok != scan.Rbrace && r.tok != scan.EOF {
		r.element()
		if !r.atComma(scan.Rbrace) {
			break
		}
		r.step()
	}
	r.exprLev--
	r.want(scan.Rbrace)
	r.nest--
}

func (r *recognizer) element() {
	r.value()
	if r.tok == scan.Colon {
		r.step()
		r.value()
	}
}

func (r *recognizer) value() {
	if r.tok == scan.Lbrace {
		r.literalValue()
		return
	}
	r.expr()
}

func (r *recognizer) typ() {
	if r.tryType() == shapeNone {
		r.reject()
	}
}

func (r *recognizer) tryType() shape {
	r.enter()
	x := r.typeShape()
	r.nest--
	return x
}

func (r *recognizer) typeShape() shape {
	switch r.tok {
	case scan.Ident:
		x := shapeIdent
		r.step()
		if r.tok == scan.Period {
			r.step()
			r.ident()
			x = shapeSelector
		}
		if r.tok == scan.Lbrack {
			r.typeInstance()
			x = shapeIndex
		}
		return x
	case scan.Lbrack:
		r.step()
		r.arrayType()
		return shapeArray
	case scan.Struct:
		r.structType()
		return shapeStruct
	case scan.Mul:
		r.step()
		r.typ()
		return shapeOther
	case scan.Func:
		r.funcType()
		return shapeOther
	case scan.Interface:
		r.interfaceType()
		return shapeOther
	case scan.Map:
		r.step()
		r.want(scan.Lbrack)
		r.typ()
		r.want(scan.Rbrack)
		r.typ()
		return shapeMap
	case scan.Chan, scan.Arrow:
		r.chanType()
		return shapeChan
	case scan.Lparen:
		r.step()
		x := r.tryType()
		if x == shapeNone {
			r.reject()
		}
		r.want(scan.Rparen)
		return x | shapeParen
	}
	return shapeNone
}

func (r *recognizer) arrayType() {
	r.exprLev++
	if r.tok == scan.Ellipsis {
		r.step()
	} else if r.tok != scan.Rbrack {
		r.rhs()
	}
	r.exprLev--
	r.want(scan.Rbrack)
	r.typ()
}

func (r *recognizer) chanType() {
	if r.tok == scan.Chan {
		r.step()
		if r.tok == scan.Arrow {
			r.step()
		}
	} else {
		r.want(scan.Arrow)
		r.want(scan.Chan)
	}
	r.typ()
}

func (r *recognizer) typeInstance() {
	r.want(scan.Lbrack)
	r.exprLev++
	args := 0
	for r.tok != scan.Rbrack && r.tok != scan.EOF {
		r.typ()
		args++
		if !r.atComma(scan.Rbrack) {
			break
		}
		r.step()
	}
	r.exprLev--
	r.want(scan.Rbrack)
	if args == 0 {
		r.reject()
	}
}

func (r *recognizer) qualifiedIdent() {
	r.ident()
	if r.tok == scan.Period {
		r.step()
		r.ident()
	}
	if r.tok == scan.Lbrack {
		r.typeInstance()
	}
}

func (r *recognizer) structType() {
	r.want(scan.Struct)
	r.want(scan.Lbrace)
	for r.tok == scan.Ident || r.tok == scan.Mul {
		r.fieldDecl()
	}
	r.want(scan.Rbrace)
}

func (r *recognizer) fieldDecl() {
	if r.tok == scan.Mul {
		r.step()
		r.qualifiedIdent()
	} else {
		r.step()
		switch {
		case r.tok == scan.Period:
			r.step()
			r.ident()
			if r.tok == scan.Lbrack {
				r.typeInstance()
			}
		case r.tok == scan.String || r.semi() || r.tok == scan.Rbrace:
		default:
			names := 1
			for r.tok == scan.Comma {
				r.step()
				r.ident()
				names++
			}
			if names == 1 && r.tok == scan.Lbrack {
				r.arrayOrInstance()
			} else {
				r.typ()
			}
		}
	}
	if r.tok == scan.String {
		r.step()
	}
	r.wantSemi()
}

func (r *recognizer) arrayOrInstance() (array bool) {
	r.want(scan.Lbrack)
	args, trailing := 0, false
	if r.tok != scan.Rbrack {
		r.exprLev++
		r.rhs()
		args = 1
		for r.tok == scan.Comma {
			r.step()
			if r.tok == scan.Rbrack {
				trailing = true
				break
			}
			r.rhs()
			args++
		}
		r.exprLev--
	}
	r.want(scan.Rbrack)
	switch args {
	case 0:
		r.typ()
		return true
	case 1:
		if r.tryType() != shapeNone {
			if trailing {
				r.reject()
			}
			return true
		}
	}
	return false
}

func (r *recognizer) funcType() {
	r.want(scan.Func)
	if r.tok == scan.Lbrack {
		r.reject()
	}
	r.params(false)
	r.params(true)
}

func (r *recognizer) params(result bool) {
	if result && r.tok != scan.Lparen {
		r.tryType()
		return
	}
	r.want(scan.Lparen)
	if r.tok != scan.Rparen {
		r.paramList(!result)
	}
	r.want(scan.Rparen)
}

func (r *recognizer) paramList(dotsOK bool) {
	var n, named, nameless, dots int
	var lastTyped, lastDots, lastUntyped, prevUntyped bool
	for r.tok != scan.Rparen && r.tok != scan.EOF {
		name, typed, isDots := r.paramDecl()
		if name || typed {
			n++
			lastTyped, lastDots, prevUntyped, lastUntyped = typed, isDots, lastUntyped, name && !typed
			switch {
			case name && typed:
				named++
			case !name:
				nameless++
			}
			if isDots {
				dots++
			}
		}
		if !r.atComma(scan.Rparen) {
			break
		}
		r.step()
	}
	if n == 0 {
		return
	}
	if named > 0 && named != n && (nameless > 0 || !lastTyped) {
		r.reject()
	}
	if dots > 0 && (!dotsOK || dots > 1 || !lastDots || named > 0 && prevUntyped) {
		r.reject()
	}
}

func (r *recognizer) paramDecl() (name, typed, dots bool) {
	switch {
	case r.tok == scan.Ident:
		r.step()
		name = true
		switch {
		case typeStart[r.tok]:
			r.typ()
			typed = true
		case r.tok == scan.Lbrack:
			name, typed = r.arrayOrInstance(), true
		case r.tok == scan.Ellipsis:
			r.dotsType()
			typed, dots = true, true
		case r.tok == scan.Period:
			r.step()
			r.ident()
			if r.tok == scan.Lbrack {
				r.typeInstance()
			}
			name, typed = false, true
		}
	case typeStart[r.tok] || r.tok == scan.Lbrack:
		r.typ()
		typed = true
	case r.tok == scan.Ellipsis:
		r.dotsType()
		typed, dots = true, true
	default:
		r.reject()
	}
	return
}

func (r *recognizer) dotsType() {
	r.want(scan.Ellipsis)
	r.typ()
}

func (r *recognizer) interfaceType() {
	r.want(scan.Interface)
	r.want(scan.Lbrace)
loop:
	for {
		switch {
		case r.tok == scan.Ident:
			r.methodOrEmbedded()
		case r.tok == scan.Tilde:
			r.embeddedElem(shapeNone)
		default:
			t := r.tryType()
			if t == shapeNone {
				break loop
			}
			r.embeddedElem(t)
		}
		r.wantSemi()
	}
	r.want(scan.Rbrace)
}

func (r *recognizer) methodOrEmbedded() {
	r.step()
	if r.tok == scan.Period {
		r.step()
		r.ident()
		if r.tok == scan.Lbrack {
			r.typeInstance()
		}
		r.embeddedElem(shapeSelector)
		return
	}
	switch r.tok {
	case scan.Lbrack:
		r.reject()
	case scan.Lparen:
		r.params(false)
		r.params(true)
	default:
		r.embeddedElem(shapeIdent)
	}
}

func (r *recognizer) embeddedElem(first shape) {
	if first == shapeNone {
		r.embeddedTerm()
	}
	for r.tok == scan.Or {
		r.step()
		r.embeddedTerm()
	}
}

func (r *recognizer) embeddedTerm() {
	if r.tok == scan.Tilde {
		r.step()
		r.typ()
		return
	}
	r.typ()
}
