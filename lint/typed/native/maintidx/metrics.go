package maintidx

import (
	"go/ast"
	"go/token"
	"math"
)

type visitor struct {
	cyc      int
	opt      map[string]int
	opd      map[string]int
	halstVol float64
	maintIdx int
}

var _ ast.Visitor = &visitor{}

func newVisitor() *visitor {
	return &visitor{cyc: 1, opt: map[string]int{}, opd: map[string]int{}}
}

func (v *visitor) Visit(n ast.Node) ast.Visitor {
	v.analyzeCyc(n)
	v.analyzeHalst(n)
	return v
}

func (v *visitor) value() float64 {
	distOpt := len(v.opt)
	distOpd := len(v.opd)

	var sumOpt, sumOpd int

	for _, val := range v.opt {
		sumOpt += val
	}

	for _, val := range v.opd {
		sumOpd += val
	}

	vocab := distOpt + distOpd
	length := sumOpt + sumOpd

	return float64(length) * math.Log2(float64(vocab))
}

func (v *visitor) calc(loc int) {
	origVal := 171.0 - 5.2*math.Log(v.halstVol) - 0.23*float64(v.cyc) - 16.2*math.Log(float64(loc))
	v.maintIdx = int(math.Max(0.0, origVal*100.0/171.0))
}

func (v *visitor) analyzeCyc(n ast.Node) {
	switch n := n.(type) {
	case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt:
		v.cyc++
	case *ast.CaseClause:
		if n.List != nil {
			v.cyc++
		}
	case *ast.CommClause:
		if n.Comm != nil {
			v.cyc++
		}
	case *ast.BinaryExpr:
		if n.Op == token.LAND || n.Op == token.LOR {
			v.cyc++
		}
	}
}

func (v *visitor) analyzeHalst(n ast.Node) {
	switch n := n.(type) {
	case *ast.FuncDecl, *ast.GenDecl:
		v.handleDecl(n)
	case *ast.ParenExpr, *ast.IndexExpr, *ast.SliceExpr, *ast.TypeAssertExpr, *ast.CallExpr, *ast.StarExpr, *ast.UnaryExpr, *ast.BinaryExpr, *ast.KeyValueExpr:
		v.handleExpr(n)
	case *ast.BasicLit, *ast.CompositeLit:
		v.handleLit(n)
	case *ast.Ident:
		v.handleIdent(n)
	case *ast.Ellipsis:
		incrIfAllTrue(v.opt, "...", []bool{n.Ellipsis.IsValid()})
	case *ast.FuncType:
		incrIfAllTrue(v.opt, "func", []bool{n.Func.IsValid()})
		v.opt["()"]++
	case *ast.ChanType:
		incrIfAllTrue(v.opt, "chan", []bool{n.Begin.IsValid()})
		incrIfAllTrue(v.opt, "<-", []bool{n.Arrow.IsValid()})
	case *ast.SendStmt, *ast.IncDecStmt, *ast.AssignStmt, *ast.GoStmt, *ast.DeferStmt, *ast.ReturnStmt, *ast.BranchStmt, *ast.BlockStmt, *ast.IfStmt, *ast.SwitchStmt, *ast.SelectStmt, *ast.ForStmt, *ast.RangeStmt:
		v.handleStmt(n)
	case *ast.CaseClause:
		v.handleCaseClause(n)
	}
}

func incrIfAllTrue(coef map[string]int, sym string, cond []bool) {
	for _, ok := range cond {
		if !ok {
			return
		}
	}
	coef[sym]++
}

func (v *visitor) handleDecl(decl ast.Node) {
	switch n := decl.(type) {
	case *ast.FuncDecl:
		if n.Recv == nil {
			v.opt[n.Name.Name]++
		} else {
			v.opt["()"]++
		}
	case *ast.GenDecl:
		if n.Lparen.IsValid() && n.Rparen.IsValid() {
			v.opt["()"]++
		}

		if n.Tok.IsOperator() {
			v.opt[n.Tok.String()]++
		} else {
			v.opd[n.Tok.String()]++
		}
	}
}

func (v *visitor) handleIdent(ident *ast.Ident) {
	if ident.Obj == nil {
		v.opt[ident.Name]++
	} else {
		if ident.Obj.Kind.String() != "func" {
			v.opd[ident.Name]++
		}
	}
}

func (v *visitor) handleLit(lit ast.Node) {
	switch n := lit.(type) {
	case *ast.BasicLit:
		if n.Kind.IsLiteral() {
			v.opd[n.Value]++
		} else {
			v.opt[n.Value]++
		}
	case *ast.CompositeLit:
		incrIfAllTrue(v.opt, "{}", []bool{n.Lbrace.IsValid(), n.Rbrace.IsValid()})
	}
}

func (v *visitor) handleExpr(expr ast.Node) {
	switch n := expr.(type) {
	case *ast.ParenExpr:
		incrIfAllTrue(v.opt, "()", []bool{n.Lparen.IsValid(), n.Rparen.IsValid()})
	case *ast.IndexExpr:
		incrIfAllTrue(v.opt, "{}", []bool{n.Lbrack.IsValid(), n.Rbrack.IsValid()})
	case *ast.SliceExpr:
		incrIfAllTrue(v.opt, "[]", []bool{n.Lbrack.IsValid(), n.Rbrack.IsValid()})
	case *ast.TypeAssertExpr:
		incrIfAllTrue(v.opt, "()", []bool{n.Lparen.IsValid(), n.Rparen.IsValid()})
	case *ast.CallExpr:
		incrIfAllTrue(v.opt, "()", []bool{n.Lparen.IsValid(), n.Rparen.IsValid()})
		incrIfAllTrue(v.opt, "...", []bool{n.Ellipsis != 0})
	case *ast.StarExpr:
		incrIfAllTrue(v.opt, "*", []bool{n.Star.IsValid()})
	case *ast.UnaryExpr:
		if n.Op.IsOperator() {
			v.opt[n.Op.String()]++
		} else {
			v.opd[n.Op.String()]++
		}
	case *ast.BinaryExpr:
		v.opt[n.Op.String()]++
	case *ast.KeyValueExpr:
		incrIfAllTrue(v.opt, ":", []bool{n.Colon.IsValid()})
	}
}

func (v *visitor) handleStmt(stmt ast.Node) {
	switch n := stmt.(type) {
	case *ast.SendStmt:
		incrIfAllTrue(v.opt, "<-", []bool{n.Arrow.IsValid()})
	case *ast.IncDecStmt:
		incrIfAllTrue(v.opt, n.Tok.String(), []bool{n.Tok.IsOperator()})
	case *ast.AssignStmt:
		if n.Tok.IsOperator() {
			v.opt[n.Tok.String()]++
		}
	case *ast.GoStmt:
		if n.Go.IsValid() {
			v.opt["go"]++
		}
	case *ast.DeferStmt:
		if n.Defer.IsValid() {
			v.opt["defer"]++
		}
	case *ast.ReturnStmt:
		if n.Return.IsValid() {
			v.opt["return"]++
		}
	case *ast.BranchStmt:
		if n.Tok.IsOperator() {
			v.opt[n.Tok.String()]++
		} else {
			v.opd[n.Tok.String()]++
		}
	case *ast.BlockStmt:
		if n.Lbrace.IsValid() && n.Rbrace.IsValid() {
			v.opt["{}"]++
		}
	case *ast.IfStmt:
		if n.If.IsValid() {
			v.opt["if"]++
		}
		if n.Else != nil {
			v.opt["else"]++
		}
	case *ast.SwitchStmt:
		if n.Switch.IsValid() {
			v.opt["switch"]++
		}
	case *ast.SelectStmt:
		if n.Select.IsValid() {
			v.opt["select"]++
		}
	case *ast.ForStmt:
		if n.For.IsValid() {
			v.opt["for"]++
		}
	case *ast.RangeStmt:
		if n.For.IsValid() {
			v.opt["for"]++
		}
		if n.Key != nil {
			if n.Tok.IsOperator() {
				v.opt[n.Tok.String()]++
			} else {
				v.opd[n.Tok.String()]++
			}
		}
		v.opt["range"]++
	}
}

func (v *visitor) handleCaseClause(cc *ast.CaseClause) {
	if cc.List == nil {
		v.opt["default"]++
	}
	if cc.Colon.IsValid() {
		v.opt[":"]++
	}
}
