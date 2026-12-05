// Package sqlbuilders holds the SQL builder checkers of unqueryvet v1.5.4 that golangci-lint 2.15.0 enables.
package sqlbuilders

import (
	"go/ast"
	"go/token"
	"go/types"
)

// SelectStarViolation is one SELECT * a builder checker found.
type SelectStarViolation struct {
	Pos, End                  token.Pos
	Message, Builder, Context string
}

type sqlBuilderChecker interface {
	isApplicable(info *types.Info, call *ast.CallExpr) bool
	checkSelectStar(call *ast.CallExpr) *SelectStarViolation
	checkChainedCalls(call *ast.CallExpr) []*SelectStarViolation
}

// Registry holds the enabled builder checkers.
type Registry struct {
	checkers []sqlBuilderChecker
}

// Config says which builder checkers run.
type Config struct {
	Squirrel, GORM, SQLx, Ent, PGX, Bun, SQLBoiler, Jet bool
}

// NewRegistry returns the checkers cfg enables.
func NewRegistry(cfg *Config) *Registry {
	r := &Registry{
		checkers: make([]sqlBuilderChecker, 0),
	}

	if cfg.Squirrel {
		r.checkers = append(r.checkers, newSquirrelChecker())
	}
	if cfg.GORM {
		r.checkers = append(r.checkers, newGORMChecker())
	}
	if cfg.SQLx {
		r.checkers = append(r.checkers, newSQLxChecker())
	}
	if cfg.Ent {
		r.checkers = append(r.checkers, newEntChecker())
	}
	if cfg.PGX {
		r.checkers = append(r.checkers, newPGXChecker())
	}
	if cfg.Bun {
		r.checkers = append(r.checkers, newBunChecker())
	}
	if cfg.SQLBoiler {
		r.checkers = append(r.checkers, newSQLBoilerChecker())
	}
	if cfg.Jet {
		r.checkers = append(r.checkers, newJetChecker())
	}

	return r
}

// Check returns what every applicable checker finds in call.
func (r *Registry) Check(info *types.Info, call *ast.CallExpr) []*SelectStarViolation {
	var violations []*SelectStarViolation

	for _, checker := range r.checkers {
		if !checker.isApplicable(info, call) {
			continue
		}

		if v := checker.checkSelectStar(call); v != nil {
			violations = append(violations, v)
		}

		chainViolations := checker.checkChainedCalls(call)
		violations = append(violations, chainViolations...)
	}

	return violations
}

// HasCheckers reports whether a checker is enabled.
func (r *Registry) HasCheckers() bool {
	return len(r.checkers) > 0
}

func isTypeFromPackage(info *types.Info, expr ast.Expr, pkgPathPrefix string) bool {
	if info == nil {
		return false
	}

	typ := info.TypeOf(expr)
	if typ == nil {
		return false
	}

	return isTypeFromPackageRecursive(typ, pkgPathPrefix)
}

func isTypeFromPackageRecursive(typ types.Type, pkgPathPrefix string) bool {
	switch t := typ.(type) {
	case *types.Named:
		if obj := t.Obj(); obj != nil {
			if pkg := obj.Pkg(); pkg != nil {
				pkgPath := pkg.Path()
				if len(pkgPath) >= len(pkgPathPrefix) && pkgPath[:len(pkgPathPrefix)] == pkgPathPrefix {
					return true
				}
			}
		}
	case *types.Pointer:
		return isTypeFromPackageRecursive(t.Elem(), pkgPathPrefix)
	}
	return false
}
