package exhaustructv5

import (
	"bytes"
	"go/ast"
	"go/token"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/exhaustructv5/internal/astutil"
	"github.com/versatile-sh/vxc/lint/typed/native/exhaustructv5/internal/structure"
)

type tagMigrationVisitor struct {
	pass      *analysis.Pass
	processor *structure.Processor

	sources map[string][]byte
}

func newTagMigrationVisitor(pass *analysis.Pass, processor *structure.Processor) *tagMigrationVisitor {
	return &tagMigrationVisitor{
		pass:      pass,
		processor: processor,
		sources:   map[string][]byte{},
	}
}

func (v *tagMigrationVisitor) run() {
	insp := v.pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	insp.Preorder([]ast.Node{new(ast.StructType)}, v.visitStructType)
}

func (v *tagMigrationVisitor) visitStructType(n ast.Node) {
	st, ok := n.(*ast.StructType)
	if !ok {
		return
	}

	if st.Fields == nil {
		return
	}

	for i, field := range st.Fields.List {
		if field.Tag == nil {
			continue
		}

		value, ok := parseExhaustructTag(field.Tag.Value)
		if !ok {
			continue
		}

		v.pass.Report(buildTagDiagnostic(field, v.placeTag(st, i), value))
	}
}

const (
	exhaustructTagKey = "exhaustruct"
	optionalTagValue  = "optional"
	optionalDirective = "//exhaustruct:optional"
	fixMessage        = "fix"
)

func parseExhaustructTag(tagLiteral string) (string, bool) {
	tag, err := strconv.Unquote(tagLiteral)
	if err != nil {
		return "", false
	}

	return lookupTag(tag, exhaustructTagKey)
}

func buildTagDiagnostic(field *ast.Field, placement tagPlacement, tagValue string) analysis.Diagnostic {
	var fixes []analysis.SuggestedFix

	if placement.canAppend || !placement.movesALineDirective() {
		fixes = []analysis.SuggestedFix{buildTagFix(field, placement, tagValue)}
	}

	return analysis.Diagnostic{
		Pos:            field.Tag.Pos(),
		Message:        `struct tag "exhaustruct" is not supported anymore, use comment directives`,
		SuggestedFixes: fixes,
	}
}

func buildTagFix(field *ast.Field, placement tagPlacement, tagValue string) analysis.SuggestedFix {
	tag := field.Tag
	newTag := removeExhaustructFromTag(tag.Value)

	start := tag.Pos()
	if newTag == "" && !placement.gapBeforeTag {
		start = field.Type.End()
	}

	edits := make([]analysis.TextEdit, 0, 1+len(placement.anchors))

	edits = append(edits, analysis.TextEdit{
		Pos:     start,
		End:     tag.End(),
		NewText: []byte(newTag),
	})

	if tagValue != optionalTagValue {
		return analysis.SuggestedFix{Message: fixMessage, TextEdits: edits}
	}

	if placement.canAppend {
		if !placement.anchors[0].optionalityDecided {
			edits[0].NewText = []byte(appendedDirective(newTag, start == field.Type.End()))
		}

		return analysis.SuggestedFix{Message: fixMessage, TextEdits: edits}
	}

	for _, a := range placement.anchors {

		if a.optionalityDecided {
			continue
		}

		directiveLine := optionalDirective + "\n"
		if !a.startsLine {
			directiveLine = "\n" + directiveLine
		}

		edits = append(edits, analysis.TextEdit{
			Pos:     a.pos,
			End:     a.pos,
			NewText: []byte(directiveLine),
		})
	}

	return analysis.SuggestedFix{Message: fixMessage, TextEdits: edits}
}

func appendedDirective(newTag string, afterType bool) string {
	if newTag != "" || afterType {
		return newTag + " " + optionalDirective
	}

	return optionalDirective
}

type tagPlacement struct {
	canAppend bool

	anchors []nameAnchor

	gapBeforeTag bool
}

type nameAnchor struct {
	pos        token.Pos
	startsLine bool

	optionalityDecided bool

	sharesLineDirective bool
}

func (p tagPlacement) movesALineDirective() bool {
	for _, a := range p.anchors {
		if a.sharesLineDirective && !a.optionalityDecided {
			return true
		}
	}

	return false
}

func (v *tagMigrationVisitor) nameAnchors(before token.Pos, field *ast.Field) []nameAnchor {
	fset := v.pass.Fset

	if len(field.Names) == 0 {
		return []nameAnchor{v.anchorAt(before, field.Pos())}
	}

	anchors := make([]nameAnchor, 0, len(field.Names))
	anchored := 0
	prev := before

	for _, name := range field.Names {
		if line := astutil.PhysicalLine(fset, name.Pos()); line != anchored {
			anchors = append(anchors, v.anchorAt(prev, name.Pos()))
			anchored = line
		}

		prev = name.End()
	}

	return anchors
}

func (v *tagMigrationVisitor) anchorAt(prev, pos token.Pos) nameAnchor {
	fset := v.pass.Fset
	o := v.processor.Directives().LookupPos(fset, pos).Optionality()
	anchor, sharesLine := v.aboveLineDirective(pos)

	return nameAnchor{
		pos:                 anchor,
		startsLine:          astutil.PhysicalLine(fset, prev) != astutil.PhysicalLine(fset, pos),
		optionalityDecided:  o.Optional || o.Enforced,
		sharesLineDirective: sharesLine,
	}
}

func (v *tagMigrationVisitor) aboveLineDirective(pos token.Pos) (anchor token.Pos, sharesLine bool) {
	fset := v.pass.Fset

	f := fset.File(pos)
	if f == nil {
		return pos, false
	}

	src := v.source(pos)
	if src == nil {
		return pos, false
	}

	line := astutil.PhysicalLine(fset, pos)
	lineStart := f.LineStart(line)

	if start, end := f.Offset(lineStart), f.Offset(pos); start >= 0 && end <= len(src) &&
		onlyLineDirective(src[start:end]) {
		return lineStart, true
	}

	const firstLine = 1

	if line <= firstLine {
		return pos, false
	}

	above := f.LineStart(line - 1)

	start, end := f.Offset(above), f.Offset(lineStart)
	if start < 0 || end > len(src) {
		return pos, false
	}

	if !isLineDirective(src[start:end]) {
		return pos, false
	}

	return above, false
}

func isLineDirective(line []byte) bool {
	return bytes.HasPrefix(line, []byte("//line ")) || bytes.HasPrefix(line, []byte("/*line "))
}

func onlyLineDirective(prefix []byte) bool {
	const opening, closing = "/*line ", "*/"

	trimmed := bytes.TrimLeft(prefix, " \t")
	if !bytes.HasPrefix(trimmed, []byte(opening)) {
		return false
	}

	_, after, found := bytes.Cut(trimmed[len(opening):], []byte(closing))
	if !found {
		return false
	}

	return len(bytes.TrimLeft(after, " \t")) == 0
}

func (v *tagMigrationVisitor) placeTag(st *ast.StructType, i int) tagPlacement {
	field := st.Fields.List[i]
	fset := v.pass.Fset

	before := st.Fields.Opening
	if i > 0 {
		before = st.Fields.List[i-1].End()
	}

	src := v.source(field.Tag.Pos())
	fieldLine := astutil.PhysicalLine(fset, field.Pos())

	return tagPlacement{
		canAppend: astutil.PhysicalLine(fset, field.Tag.End()) == fieldLine &&
			restOfLineBlank(fset, src, field.Tag.End()),
		anchors:      v.nameAnchors(before, field),
		gapBeforeTag: !spanBlank(fset, src, field.Type.End(), field.Tag.Pos()),
	}
}

func (v *tagMigrationVisitor) source(pos token.Pos) []byte {
	name := astutil.PhysicalFilename(v.pass.Fset, pos)
	if src, ok := v.sources[name]; ok {
		return src
	}

	src, err := v.pass.ReadFile(name)
	if err != nil {
		src = nil
	}

	v.sources[name] = src

	return src
}

func spanBlank(fset *token.FileSet, src []byte, from, to token.Pos) bool {
	f := fset.File(from)
	if f == nil || src == nil || to < from {
		return false
	}

	start, end := f.Offset(from), f.Offset(to)
	if start < 0 || end > len(src) {
		return false
	}

	for _, b := range src[start:end] {
		if !isGoSpace(b) {
			return false
		}
	}

	return true
}

func isGoSpace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\r' || b == '\n'
}

func restOfLineBlank(fset *token.FileSet, src []byte, pos token.Pos) bool {
	f := fset.File(pos)
	if f == nil {
		return false
	}

	if line := astutil.PhysicalLine(fset, pos); line < f.LineCount() {
		return spanBlank(fset, src, pos, f.LineStart(line+1))
	}

	return spanBlank(fset, src, pos, f.Pos(f.Size()))
}

func removeExhaustructFromTag(tagLiteral string) string {
	tag, err := strconv.Unquote(tagLiteral)
	if err != nil {
		return tagLiteral
	}

	tag = strings.Trim(cutTagEntries(tag, exhaustructTagKey), " ")
	if tag == "" {
		return ""
	}

	if strconv.CanBackquote(tag) {
		return "`" + tag + "`"
	}

	return strconv.Quote(tag)
}

func cutTagEntries(tag, key string) string {
	var kept strings.Builder

	written := 0

	for i := 0; i < len(tag); {
		entryStart := i

		entryKey, quote, ok := scanTagKey(tag, i)
		if !ok {
			break
		}

		end, ok := scanTagValue(tag, quote)
		if !ok {
			break
		}

		i = end

		if entryKey == key {

			kept.WriteString(tag[written:entryStart])

			written = i
		}
	}

	if written == 0 {
		return tag
	}

	kept.WriteString(tag[written:])

	return kept.String()
}

func scanTagKey(tag string, i int) (key string, quote int, ok bool) {
	for i < len(tag) && tag[i] == ' ' {
		i++
	}

	start := i
	for i < len(tag) && isTagKeyByte(tag[i]) {
		i++
	}

	if i == start || i+1 >= len(tag) || tag[i] != ':' || tag[i+1] != '"' {
		return "", 0, false
	}

	return tag[start:i], i + 1, true
}

func scanTagValue(tag string, quote int) (end int, ok bool) {
	for i := quote + 1; i < len(tag); i++ {
		if tag[i] == '"' {
			return i + 1, true
		}

		if tag[i] == '\\' {
			i++
		}
	}

	return 0, false
}

func isTagKeyByte(b byte) bool {
	return b > ' ' && b != ':' && b != '"' && b != 0x7f
}

func lookupTag(tag, key string) (string, bool) {
	for tag != "" {
		i := 0
		for i < len(tag) && tag[i] == ' ' {
			i++
		}
		tag = tag[i:]
		if tag == "" {
			break
		}
		i = 0
		for i < len(tag) && tag[i] > ' ' && tag[i] != ':' && tag[i] != '"' && tag[i] != 0x7f {
			i++
		}
		if i == 0 || i+1 >= len(tag) || tag[i] != ':' || tag[i+1] != '"' {
			break
		}
		name := tag[:i]
		tag = tag[i+1:]
		i = 1
		for i < len(tag) && tag[i] != '"' {
			if tag[i] == '\\' {
				i++
			}
			i++
		}
		if i >= len(tag) {
			break
		}
		qvalue := tag[:i+1]
		tag = tag[i+1:]
		if key == name {
			value, err := strconv.Unquote(qvalue)
			if err != nil {
				break
			}
			return value, true
		}
	}
	return "", false
}
