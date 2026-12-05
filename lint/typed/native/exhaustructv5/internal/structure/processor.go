// Package structure resolves the struct behind a literal, its fields, and what the directives and patterns require of them.
package structure

import (
	"go/token"
	"go/types"

	"github.com/versatile-sh/vxc/lint/typed/native/exhaustructv5/internal/astutil"
	"github.com/versatile-sh/vxc/lint/typed/native/exhaustructv5/internal/cache"
	"github.com/versatile-sh/vxc/lint/typed/native/exhaustructv5/internal/directive"
	"github.com/versatile-sh/vxc/lint/typed/native/exhaustructv5/internal/pattern"
)

type structKey struct {
	name *types.TypeName

	strct *types.Struct

	callerPkg *types.Package
}

// Processor resolves the struct behind a literal with the directives and patterns that apply to it.
type Processor struct {
	directives  *directive.Scanner
	fieldsCache *cache.Cache[*types.Struct, *structFields]
	structCache *cache.Cache[structKey, *Struct]

	enforce    pattern.List
	ignore     pattern.List
	optional   pattern.List
	allowEmpty pattern.List
}

// Option configures a Processor.
type Option func(*Processor)

// WithEnforce sets the enforce patterns.
func WithEnforce(patterns pattern.List) Option {
	return func(p *Processor) { p.enforce = patterns }
}

// WithIgnore sets the ignore patterns.
func WithIgnore(patterns pattern.List) Option {
	return func(p *Processor) { p.ignore = patterns }
}

// WithOptional sets the optional patterns.
func WithOptional(patterns pattern.List) Option {
	return func(p *Processor) { p.optional = patterns }
}

// WithAllowEmpty sets the patterns of types allowed to be empty.
func WithAllowEmpty(patterns pattern.List) Option {
	return func(p *Processor) { p.allowEmpty = patterns }
}

const cachePreallocSize = 64

// NewProcessor returns a processor reading directives through scanner.
func NewProcessor(directives *directive.Scanner, opts ...Option) *Processor {
	p := &Processor{
		directives:  directives,
		fieldsCache: cache.New[*types.Struct, *structFields](cachePreallocSize),
		structCache: cache.New[structKey, *Struct](cachePreallocSize),
	}

	for _, opt := range opts {
		opt(p)
	}

	return p
}

// Directives returns the directive scanner.
func (p *Processor) Directives() *directive.Scanner {
	return p.directives
}

// ResolveStruct returns strct, named by typeName, with what directives and patterns say about it, or nil.
func (p *Processor) ResolveStruct(
	fset *token.FileSet,
	typeName *types.TypeName,
	strct *types.Struct,
	pos token.Pos,
	callerPkg *types.Package,
) *Struct {
	if strct == nil {
		return nil
	}

	key := structKey{name: typeName, strct: strct, callerPkg: nil}
	if typeName == nil {
		key.callerPkg = callerPkg
	}

	return p.structCache.GetOrSet(key, func() *Struct {
		s := p.buildStruct(typeName, astutil.PhysicalPosition(fset, pos), callerPkg)

		p.populateFields(fset, s, strct)
		p.resolveStructDirectives(fset, s)
		p.matchStructPatterns(s)

		return s
	})
}

func (*Processor) buildStruct(typeName *types.TypeName, pos token.Position, callerPkg *types.Package) *Struct {
	if typeName != nil {
		pkg := typeName.Pkg()

		return &Struct{
			Name:        typeName.Name(),
			FullPath:    pkg.Path() + "." + typeName.Name(),
			PackageName: pkg.Name(),
			Position:    pos,
		}
	}

	return &Struct{
		Name:        AnonymousName,
		FullPath:    callerPkg.Path() + "." + AnonymousName,
		PackageName: callerPkg.Name(),
		Position:    pos,
	}
}

func (p *Processor) getStructFields(fset *token.FileSet, strct *types.Struct) *structFields {
	if fields, ok := p.fieldsCache.Get(strct); ok {
		return fields
	}

	fields := p.resolveStructFields(fset, strct)

	p.fieldsCache.Set(strct, fields)

	return fields
}

func (p *Processor) resolveStructFields(fset *token.FileSet, strct *types.Struct) *structFields {
	result := &structFields{
		strct:       strct,
		packagePath: "",
		fields:      make([]fieldInfo, 0, strct.NumFields()),
	}

	for f := range strct.Fields() {
		if result.packagePath == "" && f.Pkg() != nil {
			result.packagePath = f.Pkg().Path()
		}

		field := fieldInfo{
			name:     f.Name(),
			exported: f.Exported(),
		}

		if f.Embedded() {
			if embedded, ok := embeddedStruct(f.Type()); ok {
				field.embedded = p.getStructFields(fset, embedded)
			}
		}

		if p.directives != nil {
			o := p.directives.LookupPos(fset, f.Pos()).Optionality()

			field.enforced = o.Enforced
			field.optional = o.Optional
		}

		result.fields = append(result.fields, field)
	}

	return result
}

func (p *Processor) populateFields(fset *token.FileSet, s *Struct, strct *types.Struct) {
	s.Fields = p.buildFields(s, p.getStructFields(fset, strct))

	s.Fields.paths = indexPromotion(&s.Fields)
}

func (p *Processor) buildFields(s *Struct, resolved *structFields) Fields {
	root, pending := p.levelFields(s, resolved)
	opened := map[*types.Struct]bool{resolved.strct: true}

	for level := attribute(&root, pending); len(level) > 0; {
		occurrences := make(map[*types.Struct]int, len(level))

		for _, e := range level {
			occurrences[e.resolved.strct]++
		}

		var next []embeddedField

		for _, e := range level {
			if opened[e.resolved.strct] || occurrences[e.resolved.strct] > 1 {
				continue
			}

			opened[e.resolved.strct] = true

			sub, below := p.levelFields(s, e.resolved)

			e.owner.Items[e.index].Embedded = &sub
			next = append(next, attribute(&sub, below)...)
		}

		for r := range occurrences {
			opened[r] = true
		}

		level = next
	}

	return root
}

type embeddedField struct {
	owner    *Fields
	index    int
	resolved *structFields
}

func attribute(owner *Fields, pending []embeddedField) []embeddedField {
	for i := range pending {
		pending[i].owner = owner
	}

	return pending
}

func (p *Processor) levelFields(s *Struct, resolved *structFields) (Fields, []embeddedField) {
	fieldsExternal := resolved.packagePath != s.PackagePath()

	fields := Fields{
		PackagePath: resolved.packagePath,
		Items:       make([]Field, 0, len(resolved.fields)),
		paths:       nil,
	}

	var pending []embeddedField

	for _, sf := range resolved.fields {

		if fieldsExternal && !sf.exported && sf.embedded == nil {
			continue
		}

		fieldPath := s.FullPath + "#" + sf.name

		fields.Items = append(fields.Items, Field{
			Name:            sf.name,
			Exported:        sf.exported,
			Enforced:        sf.enforced,
			Optional:        sf.optional,
			PatternEnforced: p.enforce.MatchFullStringExcept(fieldPath, s.FullPath),
			PatternOptional: p.optional.MatchFullStringExcept(fieldPath, s.FullPath),
			Embedded:        nil,
		})

		if sf.embedded != nil {
			pending = append(pending, embeddedField{
				owner:    nil,
				index:    len(fields.Items) - 1,
				resolved: sf.embedded,
			})
		}
	}

	return fields, pending
}

func embeddedStruct(typ types.Type) (*types.Struct, bool) {
	strct, ok := types.Unalias(typ).Underlying().(*types.Struct)

	return strct, ok
}

func (p *Processor) resolveStructDirectives(fset *token.FileSet, s *Struct) {
	if p.directives == nil || !s.Position.IsValid() {
		return
	}

	dirs := p.directives.Lookup(fset, s.Position)

	s.Enforced = dirs.Contains(directive.Enforce)
	s.Ignored = dirs.Contains(directive.Ignore)
	s.Optional = dirs.Contains(directive.Optional)
}

func (p *Processor) matchStructPatterns(s *Struct) {
	s.PatternEnforced = p.enforce.MatchFullString(s.FullPath)
	s.PatternIgnored = p.ignore.MatchFullString(s.FullPath)
	s.PatternOptional = p.optional.MatchFullString(s.FullPath)
	s.AllowEmptyDecl = p.allowEmpty.MatchFullString(s.FullPath)
}
