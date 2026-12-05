package structure

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// AnonymousName is the name patterns match an anonymous struct by.
const AnonymousName = "<anonymous>"

// BlankFieldName is the name of a blank field.
const BlankFieldName = "_"

type fieldInfo struct {
	name string

	exported bool

	enforced bool

	optional bool

	embedded *structFields
}

type structFields struct {
	strct *types.Struct

	packagePath string

	fields []fieldInfo
}

// Struct is a struct type with what directives and patterns say about it.
type Struct struct {
	Name        string
	FullPath    string
	PackageName string

	Position token.Position
	Fields   Fields

	Enforced bool
	Ignored  bool
	Optional bool

	PatternEnforced bool
	PatternIgnored  bool
	PatternOptional bool

	AllowEmptyDecl bool
}

// PackagePath is the path of the package declaring s.
func (s *Struct) PackagePath() string {
	if idx := strings.LastIndex(s.FullPath, "."); idx >= 0 {
		return s.FullPath[:idx]
	}

	return s.FullPath
}

// IsEnforced reports whether s is selected for checking.
func (s *Struct) IsEnforced() bool {
	return s.Enforced || s.PatternEnforced
}

// IsIgnored reports whether s is skipped.
func (s *Struct) IsIgnored() bool {
	return s.Ignored || s.PatternIgnored
}

// IsOptional reports whether every field of s is optional.
func (s *Struct) IsOptional() bool {
	return s.Optional || s.PatternOptional
}

// SkippedFields returns the required fields lit leaves unset.
func (s *Struct) SkippedFields(lit *ast.CompositeLit, callerPkgPath string, canNamePromoted bool) []Field {

	if isNamedLiteral(lit) || len(lit.Elts) == 0 {
		return s.skippedNamed(lit, callerPkgPath, canNamePromoted)
	}

	return s.skippedPositional(len(lit.Elts), s.Fields.PackagePath != callerPkgPath)
}

func isNamedLiteral(lit *ast.CompositeLit) bool {
	if len(lit.Elts) == 0 {
		return false
	}

	_, ok := lit.Elts[0].(*ast.KeyValueExpr)

	return ok
}

func (s *Struct) skippedPositional(count int, externalPkg bool) []Field {
	items := s.Fields.Items

	if count >= len(items) {
		return nil
	}

	remaining := items[count:]
	missing := make([]Field, 0, len(remaining))

	for _, f := range remaining {
		if s.isFieldRequired(f, externalPkg) {
			missing = append(missing, f)
		}
	}

	if len(missing) == 0 {
		return nil
	}

	return missing
}

func (s *Struct) skippedNamed(lit *ast.CompositeLit, callerPkgPath string, canNamePromoted bool) []Field {
	groups := s.Fields.groupKeys(lit, callerPkgPath, canNamePromoted)

	missing := make([]Field, 0, max(len(s.Fields.Items)-groups.namedCount(), 0))

	missing = s.skippedIn(&s.Fields, groups, callerPkgPath, canNamePromoted, missing)

	if len(missing) == 0 {
		return nil
	}

	return missing
}

func (s *Struct) skippedIn(
	fs *Fields,
	groups *keyGroups,
	callerPkgPath string,
	canNamePromoted bool,
	missing []Field,
) []Field {
	externalPkg := fs.PackagePath != callerPkgPath

	for i, f := range fs.Items {
		if groups.names(i) {
			continue
		}

		if f.Name == BlankFieldName {
			continue
		}

		if !s.isFieldRequired(f, externalPkg) {
			missing = s.skippedUnder(f, groups.child(i), callerPkgPath, externalPkg, canNamePromoted, missing)

			continue
		}

		if child := groups.child(i); child != nil {
			missing = s.skippedIn(f.Embedded, child, callerPkgPath, canNamePromoted, missing)

			continue
		}

		missing = append(missing, f)
	}

	return missing
}

func (s *Struct) skippedUnder(
	f Field,
	groups *keyGroups,
	callerPkgPath string,
	externalPkg bool,
	canNamePromoted bool,
	missing []Field,
) []Field {
	if f.Embedded == nil || f.optedOut() {
		return missing
	}

	if canNamePromoted {
		return s.skippedIn(f.Embedded, groups, callerPkgPath, canNamePromoted, missing)
	}

	if !f.unreachable(externalPkg) && s.requiresAnyBelow(f.Embedded, callerPkgPath) {
		return append(missing, f)
	}

	return missing
}

func (s *Struct) requiresAnyBelow(fs *Fields, callerPkgPath string) bool {
	externalPkg := fs.PackagePath != callerPkgPath

	for _, f := range fs.Items {
		if f.Name == BlankFieldName || f.unreachable(externalPkg) {
			continue
		}

		if s.isFieldRequired(f, externalPkg) {
			return true
		}

		if f.Embedded != nil && !f.optedOut() && s.requiresAnyBelow(f.Embedded, callerPkgPath) {
			return true
		}
	}

	return false
}

type keyGroups struct {
	named    map[int]bool
	children map[int]*keyGroups
}

func (g *keyGroups) names(i int) bool {
	return g != nil && g.named[i]
}

func (g *keyGroups) namedCount() int {
	if g == nil {
		return 0
	}

	return len(g.named)
}

func (g *keyGroups) child(i int) *keyGroups {
	if g == nil {
		return nil
	}

	return g.children[i]
}

func (g *keyGroups) add(path []int) {
	for _, i := range path[:len(path)-1] {
		if g.children == nil {
			g.children = make(map[int]*keyGroups)
		}

		child := g.children[i]
		if child == nil {
			child = &keyGroups{named: nil, children: nil}
			g.children[i] = child
		}

		g = child
	}

	if g.named == nil {
		g.named = make(map[int]bool)
	}

	g.named[path[len(path)-1]] = true
}

func (fs *Fields) groupKeys(lit *ast.CompositeLit, callerPkgPath string, canNamePromoted bool) *keyGroups {
	paths := fs.paths
	if paths == nil {

		paths = directPaths(fs)
	}

	groups := &keyGroups{named: make(map[int]bool, len(lit.Elts)), children: nil}

	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			continue
		}

		key, ok := kv.Key.(*ast.Ident)
		if !ok {
			continue
		}

		path := paths[promotionKey(callerPkgPath, key.Name)]
		if len(path) == 1 || (canNamePromoted && len(path) > 1) {
			groups.add(path)
		}
	}

	return groups
}

func directPaths(fs *Fields) map[string][]int {
	paths := make(map[string][]int, len(fs.Items))

	for i := range fs.Items {
		key := promotionKey(fs.PackagePath, fs.Items[i].Name)
		if _, seen := paths[key]; !seen {
			paths[key] = []int{i}
		}
	}

	return paths
}

func (f Field) optedOut() bool {
	return f.Optional || f.PatternOptional
}

func (s *Struct) isFieldRequired(f Field, externalPkg bool) bool {

	if f.unreachable(externalPkg) {
		return false
	}

	if f.Enforced {
		return true
	}

	if f.Optional {
		return false
	}

	if f.PatternEnforced {
		return true
	}

	if f.PatternOptional {
		return false
	}

	if s.IsOptional() {
		return false
	}

	return true
}

// Field is a field of a struct, by name.
type Field struct {
	Name     string
	Exported bool
	Enforced bool
	Optional bool

	PatternEnforced bool
	PatternOptional bool

	Shadowed bool

	Embedded *Fields
}

func (f Field) unreachable(externalPkg bool) bool {
	return f.Shadowed || (externalPkg && !f.Exported)
}

func indexPromotion(fs *Fields) map[string][]int {
	paths := make(map[string][]int, len(fs.Items))
	blocked := make(map[string]bool)

	for level := []promotionLevel{{fields: fs, path: nil}}; len(level) > 0; {
		atDepth := namesAtDepth(level)

		level = indexLevel(level, paths, blocked, atDepth)

		for name := range atDepth {
			blocked[name] = true
		}
	}

	return paths
}

type promotionLevel struct {
	fields *Fields
	path   []int
}

func promotionKey(pkgPath, name string) string {
	if token.IsExported(name) {
		return name
	}

	return pkgPath + "." + name
}

func namesAtDepth(level []promotionLevel) map[string]int {
	counts := make(map[string]int)

	for _, l := range level {
		for _, item := range l.fields.Items {
			counts[promotionKey(l.fields.PackagePath, item.Name)]++
		}
	}

	return counts
}

func indexLevel(
	level []promotionLevel,
	paths map[string][]int,
	blocked map[string]bool,
	atDepth map[string]int,
) []promotionLevel {
	var next []promotionLevel

	for _, l := range level {
		for i := range l.fields.Items {
			item := &l.fields.Items[i]
			path := append(append(make([]int, 0, len(l.path)+1), l.path...), i)

			key := promotionKey(l.fields.PackagePath, item.Name)

			item.Shadowed = blocked[key] || atDepth[key] > 1
			if !item.Shadowed {
				paths[key] = path
			}

			if item.Embedded != nil {
				next = append(next, promotionLevel{fields: item.Embedded, path: path})
			}
		}
	}

	return next
}

// Fields are the fields of one embedding level of a struct.
type Fields struct {
	PackagePath string
	Items       []Field

	paths map[string][]int
}

// FormatFieldNames joins the names of fields for a message.
func FormatFieldNames(fields []Field) string {
	switch len(fields) {
	case 0:
		return ""
	case 1:
		return fields[0].Name
	}

	var b strings.Builder

	b.Grow(len(fields))
	b.WriteString(fields[0].Name)

	for _, s := range fields[1:] {
		b.WriteString(", ")
		b.WriteString(s.Name)
	}

	return b.String()
}
