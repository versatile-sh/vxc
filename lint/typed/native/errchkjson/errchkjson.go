// Package errchkjson is the errchkjson analyzer of github.com/breml/errchkjson v0.5.0 (MIT), owned by vxc.
// It reports unsupported types passed to the encoding/json and encoding/json/v2 functions and the error checks that can be omitted.
package errchkjson

import (
	"cmp"
	"errors"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

// Analyzer reports what the hosted errchkjson reports with its default settings.
var Analyzer = New(typedapi.ErrchkjsonSettings{})

// Configure builds the analyzer from a linters.settings.errchkjson entry.
func Configure(m map[string]any) (*analysis.Analyzer, error) {
	s, err := typedapi.DecodeSettings[typedapi.ErrchkjsonSettings]("errchkjson", m)
	if err != nil {
		return nil, err
	}
	return New(s), nil
}

// New builds the analyzer: the safe returns of json.Marshal are skipped unless check-error-free-encoding is set.
func New(s typedapi.ErrchkjsonSettings) *analysis.Analyzer {
	e := &errchkjson{omitSafe: !s.CheckErrorFreeEncoding, reportNoExported: s.ReportNoExported}
	return &analysis.Analyzer{
		Name: "errchkjson",
		Doc:  "Checks types passed to the json encoding functions. Reports unsupported types and reports occurrences where the check for the returned error can be omitted.",
		Run:  e.run,
	}
}

type errchkjson struct {
	omitSafe         bool
	reportNoExported bool
}

func (e *errchkjson) run(pass *analysis.Pass) (interface{}, error) {
	for _, file := range pass.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			return e.inspect(pass, n)
		})
	}

	return nil, nil
}

func (e *errchkjson) inspect(pass *analysis.Pass, n ast.Node) bool {
	switch n := n.(type) {
	case *ast.ReturnStmt:

		for _, result := range n.Results {
			if ce, _, _, ok := jsonFuncCall(pass, result); ok {
				e.inspectCall(pass, ce)
				continue
			}
			e.inspectExprs(pass, result)
		}
		return false

	case *ast.ExprStmt:
		return !e.inspectJSONCall(pass, n.X, blankIdentifier)

	case *ast.DeferStmt:
		return !e.inspectJSONCall(pass, n.Call, blankIdentifier)

	case *ast.GoStmt:
		return !e.inspectJSONCall(pass, n.Call, blankIdentifier)

	case *ast.CallExpr:

		return !e.inspectJSONCall(pass, n, errorUsed)

	case *ast.AssignStmt:
		return e.inspectAssignment(pass, n.Lhs, n.Rhs, false)

	case *ast.ValueSpec:
		lhs := make([]ast.Expr, 0, len(n.Names))
		for _, name := range n.Names {
			lhs = append(lhs, name)
		}
		return e.inspectAssignment(pass, lhs, n.Values, true)
	}

	return true
}

func (e *errchkjson) inspectAssignment(pass *analysis.Pass, lhs []ast.Expr, rhs []ast.Expr, valueSpec bool) bool {
	if len(rhs) == 1 {
		_, _, jf, ok := jsonFuncCall(pass, rhs[0])
		if !ok || len(lhs) <= jf.errIdx {
			return true
		}
		errorTarget := evaluateMarshalErrorTarget(lhs[jf.errIdx])

		if valueSpec && !jf.v2 && !jf.alwaysOmitSafe && errorTarget == variableAssignment {
			errorTarget = errorUsed
		}
		e.inspectJSONCall(pass, rhs[0], errorTarget)
		e.inspectExprs(pass, lhs...)
		return false
	}

	if len(lhs) != len(rhs) {
		return true
	}

	for i, expr := range rhs {
		_, _, jf, ok := jsonFuncCall(pass, expr)
		if ok && jf.errIdx == 0 {
			e.inspectJSONCall(pass, expr, evaluateMarshalErrorTarget(lhs[i]))
			continue
		}
		e.inspectExprs(pass, expr)
	}
	e.inspectExprs(pass, lhs...)
	return false
}

func (e *errchkjson) inspectJSONCall(pass *analysis.Pass, expr ast.Expr, errorTarget marshalErrorTarget) bool {
	ce, fnName, jf, ok := jsonFuncCall(pass, expr)
	if !ok {
		return false
	}
	e.handleJSONMarshal(pass, ce, fnName, jf, errorTarget)
	e.inspectCall(pass, ce)
	return true
}

func (e *errchkjson) inspectCall(pass *analysis.Pass, ce *ast.CallExpr) {
	e.inspectExprs(pass, ce.Fun)
	e.inspectExprs(pass, ce.Args...)
}

func (e *errchkjson) inspectExprs(pass *analysis.Pass, exprs ...ast.Expr) {
	for _, expr := range exprs {
		ast.Inspect(expr, func(n ast.Node) bool {
			return e.inspect(pass, n)
		})
	}
}

func jsonFuncCall(pass *analysis.Pass, expr ast.Expr) (*ast.CallExpr, string, jsonFunc, bool) {
	ce, ok := ast.Unparen(expr).(*ast.CallExpr)
	for ok && len(ce.Args) == 1 && pass.TypesInfo.Types[ce.Fun].IsType() {
		ce, ok = ast.Unparen(ce.Args[0]).(*ast.CallExpr)
	}
	if !ok {
		return nil, "", jsonFunc{}, false
	}
	fn, _ := typeutil.Callee(pass.TypesInfo, ce).(*types.Func)
	if fn == nil {
		return nil, "", jsonFunc{}, false
	}
	jf, ok := jsonFuncs[fn.FullName()]
	if sel, isSel := ast.Unparen(ce.Fun).(*ast.SelectorExpr); ok && isSel {
		if selection := pass.TypesInfo.Selections[sel]; selection != nil && selection.Kind() == types.MethodExpr {

			jf.argIdx++
			jf.methodExpr = true
		}
	}
	return ce, fn.FullName(), jf, ok
}

func evaluateMarshalErrorTarget(n ast.Expr) marshalErrorTarget {
	if errIdent, ok := n.(*ast.Ident); ok {
		if errIdent.Name == "_" {
			return blankIdentifier
		}
	}
	return variableAssignment
}

type marshalErrorTarget int

const (
	blankIdentifier = iota
	variableAssignment
	errorUsed
)

type jsonFunc struct {
	argIdx         int
	errIdx         int
	alwaysOmitSafe bool
	v2             bool
	encoderOpts    bool
	methodExpr     bool
}

var jsonFuncs = map[string]jsonFunc{
	"encoding/json.Marshal":           {argIdx: 0, errIdx: 1},
	"encoding/json.MarshalIndent":     {argIdx: 0, errIdx: 1},
	"(*encoding/json.Encoder).Encode": {argIdx: 0, errIdx: 0, alwaysOmitSafe: true},
	"encoding/json/v2.Marshal":        {argIdx: 0, errIdx: 1, v2: true},
	"encoding/json/v2.MarshalWrite":   {argIdx: 1, errIdx: 0, alwaysOmitSafe: true, v2: true},
	"encoding/json/v2.MarshalEncode":  {argIdx: 1, errIdx: 0, alwaysOmitSafe: true, v2: true, encoderOpts: true},
}

func (e *errchkjson) handleJSONMarshal(pass *analysis.Pass, ce *ast.CallExpr, fnName string, jf jsonFunc, errorTarget marshalErrorTarget) {
	argTypes := callArgTypes(pass, ce, jf.v2 || jf.methodExpr)
	if len(argTypes) <= jf.argIdx {
		return
	}

	omitSafe := e.omitSafe || jf.alwaysOmitSafe

	var err error
	var noExported bool
	if jf.v2 && len(argTypes) > jf.argIdx+1 {

		err = fmt.Errorf("options passed, safety of the encoding can not be determined")
	} else {
		t := argTypes[jf.argIdx]
		if t == nil {

			if errorTarget == blankIdentifier {
				pass.Reportf(ce.Pos(), "Type of argument to `%s` could not be evaluated and error return value is not checked", fnName)
			}
			return
		}

		isPtr := false
		if p, ok := t.(*types.Pointer); ok {
			t = p.Elem()
			isPtr = true
		}

		err, noExported = e.jsonSafeArg(t, isPtr, jf.v2)
		if jf.v2 && err != nil && safeConstantArgV2(pass, ce, jf, t) {
			err = nil
		}
		if jf.encoderOpts {

			err = demoteUnsupported(err)
		}
	}

	if noExported {
		pass.Reportf(ce.Pos(), "Error argument passed to `%s` does not contain any exported field", fnName)
	}
	if err != nil {
		if isUnsupported(err) {
			pass.Reportf(ce.Pos(), "`%s` for %v", fnName, err)
			return
		}

		if errorTarget == blankIdentifier {
			pass.Reportf(ce.Pos(), "Error return value of `%s` is not checked: %v", fnName, err)
		}
	}
	if err == nil && errorTarget == variableAssignment && !omitSafe {
		pass.Reportf(ce.Pos(), "Error return value of `%s` is checked but passed argument is safe", fnName)
	}

	if err == nil && errorTarget == blankIdentifier && omitSafe {
		pass.Reportf(ce.Pos(), "Error return value of `%s` is not checked", fnName)
	}
}

const (
	allowedBasicTypes       = types.IsBoolean | types.IsInteger | types.IsString
	allowedMapKeyBasicTypes = types.IsInteger | types.IsString
	unsupportedBasicTypes   = types.IsComplex
)

func safeConstantArgV2(pass *analysis.Pass, ce *ast.CallExpr, jf jsonFunc, t types.Type) bool {
	if len(ce.Args) <= jf.argIdx {

		return false
	}
	tv, ok := pass.TypesInfo.Types[ce.Args[jf.argIdx]]
	if !ok || tv.Value == nil {
		return false
	}

	if implementsMarshaler(t, true) || t.String() == "encoding/json.Number" {
		return false
	}
	b, ok := t.Underlying().(*types.Basic)
	if !ok {
		return false
	}
	switch {
	case b.Info()&types.IsString != 0:
		return tv.Value.Kind() == constant.String && utf8.ValidString(constant.StringVal(tv.Value))
	case b.Info()&types.IsFloat != 0:
		return true
	}
	return false
}

func callArgTypes(pass *analysis.Pass, ce *ast.CallExpr, expandTuple bool) []types.Type {
	if expandTuple && len(ce.Args) == 1 {
		if tuple, ok := pass.TypesInfo.TypeOf(ce.Args[0]).(*types.Tuple); ok {
			argTypes := make([]types.Type, 0, tuple.Len())
			for v := range tuple.Variables() {
				argTypes = append(argTypes, v.Type())
			}
			return argTypes
		}
	}

	argTypes := make([]types.Type, 0, len(ce.Args))
	for _, arg := range ce.Args {
		argTypes = append(argTypes, pass.TypesInfo.TypeOf(arg))
	}
	return argTypes
}

type safeState struct {
	v2 bool

	compat bool

	versions goVersions

	inProgress map[inProgressKey]bool

	results map[safeResultKey]error
}

type inProgressKey struct {
	t types.Type

	addr bool
}

type safeResultKey struct {
	t        types.Type
	versions goVersions

	addr bool
}

func newSafeState(v2 bool) *safeState {
	st := &safeState{
		v2:         v2,
		inProgress: map[inProgressKey]bool{},
		results:    map[safeResultKey]error{},
		versions:   allVersionsV1,
	}
	if v2 {
		st.versions = allVersions
	}
	return st
}

func (e *errchkjson) jsonSafeArg(t types.Type, addr bool, v2 bool) (err error, noExported bool) {
	st := newSafeState(v2)
	st.compat = !v2
	err = e.jsonSafe(t, 0, addr, st)
	_, noExported = err.(noexported)
	if !v2 && (err == nil || noExported || isDemoted(err)) {
		fullErr := e.jsonSafe(t, 0, addr, newSafeState(v2))
		if isUnsupported(fullErr) || (fullErr != nil && !isDemoted(err)) {
			err = fullErr
		}
	}
	return err, noExported
}

func (e *errchkjson) jsonSafe(t types.Type, level int, addr bool, st *safeState) (err error) {

	addr = addr && !st.v2

	progressKey := inProgressKey{t: t, addr: addr && st.compat}
	if st.inProgress[progressKey] {

		if st.compat {
			return nil
		}
		return fmt.Errorf("unsafe recursive type `%s` found", t.String())
	}
	resultKey := safeResultKey{t: t, versions: st.versions, addr: addr}
	if res, ok := st.results[resultKey]; ok {
		return res
	}

	_, isNamed := types.Unalias(t).(*types.Named)
	_, isStruct := t.Underlying().(*types.Struct)
	if isNamed || isStruct {
		st.inProgress[progressKey] = true
		defer func() {
			delete(st.inProgress, progressKey)

			st.results[resultKey] = err
		}()
	}

	if implementsMarshaler(t, st.v2) {
		return fmt.Errorf("unsafe type `%s` found", t.String())
	}

	if addr && implementsMarshaler(t, true) {
		if st.compat {
			return nil
		}
		return fmt.Errorf("unsafe type `%s` found", t.String())
	}

	if st.v2 && isTimeDuration(t) {
		return newUnsupportedError(fmt.Errorf("unsupported type `%s` found", t.String()))
	}

	switch ut := t.Underlying().(type) {
	case *types.Basic:
		if ut.Info()&allowedBasicTypes > 0 {
			if ut.Info()&types.IsString > 0 {
				if t.String() == "encoding/json.Number" {
					return fmt.Errorf("unsafe type `%s` found", t.String())
				}

				if st.v2 {
					return fmt.Errorf("unsafe type `%s` found", t.String())
				}
			}
			return nil
		}
		if ut.Info()&unsupportedBasicTypes > 0 {
			return newUnsupportedError(fmt.Errorf("unsupported type `%s` found", ut.String()))
		}
		switch ut.Kind() {
		case types.UntypedNil:
			return nil
		case types.UnsafePointer:
			return newUnsupportedError(fmt.Errorf("unsupported type `%s` found", ut.String()))
		default:

			return fmt.Errorf("unsafe type `%s` found", ut.String())
		}

	case *types.Array:
		if ut.Len() == 0 {

			return nil
		}

		return e.jsonSafe(ut.Elem(), level+1, addr, st)

	case *types.Slice:

		return e.jsonSafe(ut.Elem(), level+1, true, st)

	case *types.Struct:
		if st.v2 {
			return e.jsonSafeStructV2(t, ut, level, st)
		}
		return e.jsonSafeStruct(t, ut, level, addr, st)

	case *types.Pointer:

		return e.jsonSafe(ut.Elem(), level+1, true, st)

	case *types.Map:

		return combineErrors(jsonSafeMapKey(ut.Key(), st.v2), e.jsonSafe(ut.Elem(), level+1, false, st))

	case *types.Chan, *types.Signature:

		return newUnsupportedError(fmt.Errorf("unsupported type `%s` found", ut.String()))

	default:

		return fmt.Errorf("unsafe type `%s` found", t.String())
	}
}

func (e *errchkjson) jsonSafeStruct(t types.Type, ut *types.Struct, level int, addr bool, st *safeState) error {
	var partial error
	var firstUnsupported error
	var rejected goVersions
	for _, f := range collectFieldsV1(t, ut) {
		if st.compat && f.unexported {
			continue
		}
		var err error
		encodedBy := f.encodedBy & st.versions
		if encodedBy != 0 {

			outerVersions := st.versions
			st.versions = encodedBy
			err = e.jsonSafe(f.field.Type(), level+1, addr || f.viaPtr, st)
			st.versions = outerVersions
		}
		if isUnsupported(err) {
			if firstUnsupported == nil {
				firstUnsupported = err
			}
			rejected |= encodedBy
			if rejected == st.versions {
				return firstUnsupported
			}
			err = demoteUnsupported(err)
		} else if f.tagErr != nil {
			err = f.tagErr
		}
		switch {
		case err == nil || partial != nil:

		case isDemoted(err):
			partial = err
		default:
			return err
		}
	}
	if partial != nil {
		return partial
	}
	if st.compat && e.reportNoExported && level == 0 {
		for i := range ut.NumFields() {
			if ut.Field(i).Exported() && !ignoredField(ut, i) {
				return nil
			}
		}
		return newNoexportedError(fmt.Errorf("struct does not export any field"))
	}
	return nil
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
		quoted := tag[:i+1]
		tag = tag[i+1:]
		if key == name {
			value, err := strconv.Unquote(quoted)
			if err != nil {
				break
			}
			return value, true
		}
	}
	return "", false
}

func ignoredField(ut *types.Struct, i int) bool {
	tag, _ := lookupTag(ut.Tag(i), "json")
	return tag == "-"
}

type fieldV1 struct {
	field   *types.Var
	path    []int
	name    string
	hasName bool
	viaPtr  bool

	unexported bool

	embedded bool

	fallback bool

	encodedBy goVersions
	tagErr    error
}

func collectFieldsV1(t types.Type, ut *types.Struct) []fieldV1 {
	var fields []fieldV1
	for _, version := range versionsV1 {
		for _, f := range collectVersionFieldsV1(t, ut, version) {
			i, found := slices.BinarySearchFunc(fields, f.path, func(f fieldV1, path []int) int {
				return slices.Compare(f.path, path)
			})
			if found {
				fields[i].encodedBy |= f.encodedBy
				continue
			}
			fields = slices.Insert(fields, i, f)
		}
	}
	return fields
}

func collectVersionFieldsV1(t types.Type, ut *types.Struct, version goVersions) []fieldV1 {
	type embeddedV1 struct {
		ut            *types.Struct
		path          []int
		viaPtr        bool
		unexported    bool
		visitChildren bool
	}

	var fields, fallbacks []fieldV1
	queue := []embeddedV1{{ut: ut, visitChildren: true}}
	var seen typeutil.Map
	seen.Set(t, true)
	for qi := 0; qi < len(queue); qi++ {
		qe := queue[qi]
		for i := range qe.ut.NumFields() {
			f := newFieldV1(qe.ut, i, version)
			if f == nil {
				continue
			}
			f.path = append(slices.Clip(qe.path), i)
			f.viaPtr = qe.viaPtr
			f.unexported = f.unexported || qe.unexported

			switch {
			case f.embedded:
				tf := indirectType(f.field.Type())
				if qe.visitChildren {
					queue = append(queue, embeddedV1{
						ut:            tf.Underlying().(*types.Struct),
						path:          f.path,
						viaPtr:        f.viaPtr || tf != f.field.Type(),
						unexported:    f.unexported,
						visitChildren: seen.At(tf) == nil,
					})
				}
				seen.Set(tf, true)
			case f.fallback:
				fallbacks = append(fallbacks, *f)
			default:
				fields = append(fields, *f)
			}
		}
	}

	dominant := dominantFields(fields, func(f fieldV1) (string, int, bool) {
		return f.name, len(f.path), f.hasName
	})
	for i := range fields {
		if dominant[i] {
			fields[i].encodedBy = version
		}
	}

	if n := len(fallbacks); n == 1 || (n > 1 && len(fallbacks[0].path) != len(fallbacks[1].path)) {
		fallbacks[0].encodedBy = version
	}
	return append(fields, fallbacks...)
}

func newFieldV1(ut *types.Struct, i int, version goVersions) *fieldV1 {
	field := ut.Field(i)

	if ignoredField(ut, i) || (!field.Exported() && (!field.Embedded() || !isStruct(field.Type()))) {
		return nil
	}

	tag, _ := lookupTag(ut.Tag(i), "json")
	name, hasName, options := parseJSONTagV1(tag, version)
	if !hasName {
		name = field.Name()
	}

	_, canEmbed := indirectType(field.Type()).Underlying().(*types.Struct)
	f := &fieldV1{
		field:    field,
		name:     name,
		hasName:  hasName,
		embedded: field.Embedded() && !hasName && canEmbed,
		tagErr:   formatOptionErrorV1(field, tag),
	}
	f.unexported = !field.Exported() && f.tagErr == nil

	switch {
	case version == go126 && (options["inline"] || options["unknown"]):

		f.embedded = canEmbed
		f.fallback = isFallbackV1(field.Type())
		if f.hasName || (f.embedded && options["unknown"]) || (!f.embedded && !f.fallback) {
			return nil
		}
	case version == go127 && options["embed"] && !f.hasName:

		f.embedded = canEmbed
		f.fallback = isFallbackV1(field.Type())
	}

	if version != legacyV1 && !field.Exported() && !f.embedded && unexportedMethodsV2(field.Type(), options["omitzero"]) {
		return nil
	}
	return f
}

func isValidNameV1(name string) bool {
	for _, r := range name {
		if !strings.ContainsRune("!#$%&()*+-./:;<=>?@[]^_{|}~ ", r) && !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

func formatOptionErrorV1(field *types.Var, tag string) error {
	option, ok := formatOptionWithValue(tag)
	if !ok {
		return nil
	}
	name, options := parseJSONTag(tag)
	if field.Embedded() && name == "" && isStruct(field.Type()) {
		return nil
	}
	if !field.Exported() && unexportedMethodsV2(field.Type(), slices.Contains(options, "omitzero")) {
		return nil
	}
	return fmt.Errorf("unsafe struct tag option `%s` on field `%s` found", option, field.Name())
}

func isFallbackV1(t types.Type) bool {
	t = indirectType(t)
	if isJSONTextValue(t) {
		return true
	}
	m, ok := t.Underlying().(*types.Map)
	if !ok {
		return false
	}
	b, ok := m.Key().Underlying().(*types.Basic)
	return ok && b.Info()&types.IsString > 0 && !implementsJSONMethods(m.Key())
}

func parseJSONTagV1(tag string, version goVersions) (name string, hasName bool, options map[string]bool) {
	if version == legacyV1 {
		name, _ := parseJSONTag(tag)
		return name, name != "" && isValidNameV1(name), nil
	}

	consume := func(allowQuoted bool) (value string, n int, ok bool) {
		if !allowQuoted && version != go126 && strings.HasPrefix(tag, "'") {
			if n = strings.IndexByte(tag, ','); n < 0 {
				n = len(tag)
			}
			return "", n, false
		}
		return consumeTagOptionValue(tag)
	}

	if tag != "" && tag[0] != ',' {
		n := strings.IndexAny(tag, ",\\'\"`")
		switch {
		case n < 0:
			n = len(tag)
			name, hasName = tag, true
		case tag[n] == ',':
			name, hasName = tag[:n], true
		default:

			name, n, hasName = consume(false)
		}
		name = string([]rune(name))
		tag = tag[n:]
	}

	options = map[string]bool{}
	for tag != "" {
		tag = strings.TrimPrefix(tag, ",")
		option, n, _ := consume(false)
		tag = tag[n:]
		if value, ok := strings.CutPrefix(tag, ":"); ok && (option == "case" || option == "format") {
			tag = value

			if value, n, ok := consume(option == "format"); ok && (value != "" || version == go126 || option == "case") {
				tag = tag[n:]
			}
		}
		options[option] = true
	}
	return name, hasName, options
}

func dominantFields[F any](fields []F, info func(F) (name string, depth int, hasName bool)) []bool {
	byName := map[string][]int{}
	for i, f := range fields {
		name, _, _ := info(f)
		byName[name] = append(byName[name], i)
	}
	compare := func(x, y int) int {
		_, xDepth, xHasName := info(fields[x])
		_, yDepth, yHasName := info(fields[y])
		return cmp.Or(cmp.Compare(xDepth, yDepth), boolCompare(!xHasName, !yHasName))
	}
	dominant := make([]bool, len(fields))
	for _, fs := range byName {
		slices.SortStableFunc(fs, compare)
		if len(fs) == 1 || compare(fs[0], fs[1]) != 0 {
			dominant[fs[0]] = true
		}
	}
	return dominant
}

type fieldV2 struct {
	field   *types.Var
	path    []int
	name    string
	hasName bool

	regular goVersions

	embedded goVersions
	options  map[string]bool

	formatOption string
	format       string
}

type embeddedV2 struct {
	t             types.Type
	ut            *types.Struct
	path          []int
	visitChildren bool
}

type pathError struct {
	path []int
	err  error

	typeError bool
}

type structFieldsV2 struct {
	fields    []fieldV2
	fallbacks []fieldV2
	errs      []pathError
	root      structState
	exported  int
}

func (e *errchkjson) jsonSafeStructV2(t types.Type, ut *types.Struct, level int, st *safeState) error {
	versions := []goVersions{go126, go127}
	collected := make([]structFieldsV2, len(versions))
	encoded := make([][]fieldV2, len(versions))
	encodedBy := map[*types.Var]goVersions{}
	for i, version := range versions {
		collected[i] = collectFieldsV2(t, ut, version)
		encoded[i] = collected[i].encodedFields()
		for _, f := range encoded[i] {
			encodedBy[f.field] |= version
		}
	}

	typeErrs := map[*types.Var]error{}
	checkType := func(f fieldV2) error {
		if err, ok := typeErrs[f.field]; ok {
			return err
		}

		outerVersions := st.versions
		st.versions &= encodedBy[f.field]
		err := e.jsonSafe(f.field.Type(), level+1, false, st)
		st.versions = outerVersions
		typeErrs[f.field] = err
		return err
	}

	var errs []pathError
	versionErrs := map[goVersions][]pathError{}
	var rejected goVersions
	var root structState
	exported := 0
	for i, version := range versions {
		c := collected[i]

		root, exported = c.root, c.exported
		fieldErrs := c.errs
		for _, f := range encoded[i] {
			err := checkType(f)
			if version == go126 && f.format != "" {

				elem, _ := derefPointers(f.field.Type())
				switch {
				case !formatSupportedGo126(f.field.Type(), f.format):
					err = newUnsupportedError(fmt.Errorf("unsupported struct tag option `%s` on field `%s` found: invalid value for type `%s`", f.formatOption, f.field.Name(), f.field.Type().String()))
				case isTimeDuration(elem):

					err = nil
				}
			}
			if err != nil {
				fieldErrs = append(fieldErrs, pathError{path: f.path, err: err, typeError: true})
			}
		}
		for _, pe := range fieldErrs {
			ve, isVersionError := errors.AsType[versionError](pe.err)
			switch {
			case isUnsupported(pe.err):
				rejected |= version
			case isVersionError && ve.versions&version != 0:
				rejected |= version
			case isVersionError:

				if ve.other == nil {
					continue
				}
				pe.err = ve.other
			}
			errs = append(errs, pe)
			versionErrs[version] = append(versionErrs[version], pe)
		}
	}

	comparePath := func(a, b pathError) int {
		return cmp.Or(slices.Compare(a.path, b.path), boolCompare(a.typeError, b.typeError))
	}
	slices.SortStableFunc(errs, comparePath)
	if len(errs) > 0 {
		first := errs[0].err
		switch rejected {
		case 0:
			return first
		case allVersions:
			for _, pe := range errs {
				if isUnsupported(pe.err) {
					return pe.err
				}
			}
			return newUnsupportedError(fmt.Errorf("unsupported struct definition (rejected by all versions of encoding/json/v2) found: %w", first))
		default:
			ve := versionError{err: demoteUnsupported(first), versions: rejected}
			if others := versionErrs[allVersions&^rejected]; len(others) > 0 {
				ve.other = slices.MinFunc(others, comparePath).err
			}
			return ve
		}
	}
	if e.reportNoExported && level == 0 && exported == 0 {
		return newNoexportedError(fmt.Errorf("struct does not export any field"))
	}

	if ut.NumFields() > 0 && !root.hasAnyJSONField && !root.hasAnyJSONTag {
		return newUnsupportedError(fmt.Errorf("unsupported struct `%s` without exported fields found", t.String()))
	}
	return nil
}

func collectFieldsV2(t types.Type, ut *types.Struct, version goVersions) structFieldsV2 {
	var c structFieldsV2
	queue := []embeddedV2{{t: t, ut: ut, visitChildren: true}}

	var seen typeutil.Map
	seen.Set(t, true)
	for qi := 0; qi < len(queue); qi++ {
		qe := queue[qi]
		s := structState{names: map[string]goVersions{}}
		for i := range qe.ut.NumFields() {
			path := append(slices.Clip(qe.path), i)
			f, err := checkFieldV2(qe.ut, i, qe.t, &s)
			if err != nil {
				c.errs = append(c.errs, pathError{path: path, err: err})
			}
			if f.field == nil {
				continue
			}
			if qi == 0 && f.field.Exported() {
				c.exported++
			}
			f.path = path
			switch {
			case f.embedded&version != 0:
				tf := indirectType(f.field.Type())
				if tut, ok := tf.Underlying().(*types.Struct); ok {
					if qe.visitChildren {
						queue = append(queue, embeddedV2{
							t:             tf,
							ut:            tut,
							path:          path,
							visitChildren: seen.At(tf) == nil,
						})
					}
					seen.Set(tf, true)
					continue
				}

				if _, ok := tf.Underlying().(*types.Map); ok || isJSONTextValue(tf) {
					c.fallbacks = append(c.fallbacks, f)
				}
			case f.regular&version != 0:
				c.fields = append(c.fields, f)
			}
		}
		if qi == 0 {

			c.root = s
			continue
		}
		if qe.ut.NumFields() > 0 && !s.hasAnyJSONField && !s.hasAnyJSONTag {
			c.errs = append(c.errs, pathError{
				path: append(slices.Clip(qe.path), math.MaxInt),
				err:  newUnsupportedError(fmt.Errorf("unsupported struct `%s` without exported fields found", qe.t.String())),
			})
		}
	}
	return c
}

func (c structFieldsV2) encodedFields() []fieldV2 {
	dominant := dominantFields(c.fields, func(f fieldV2) (string, int, bool) {
		return f.name, len(f.path), f.hasName
	})
	var encoded []fieldV2
	for i, f := range c.fields {
		if dominant[i] {
			encoded = append(encoded, f)
		}
	}

	if n := len(c.fallbacks); n == 1 || (n > 1 && len(c.fallbacks[0].path) != len(c.fallbacks[1].path)) {
		encoded = append(encoded, c.fallbacks[0])
	}
	return encoded
}

func boolCompare(x, y bool) int {
	switch {
	case x == y:
		return 0
	case !x:
		return -1
	default:
		return +1
	}
}

type structState struct {
	hasAnyJSONTag   bool
	hasAnyJSONField bool

	names map[string]goVersions

	fallbacks goVersions
}

func checkFieldV2(ut *types.Struct, i int, t types.Type, s *structState) (fieldV2, error) {
	field := ut.Field(i)
	tag, hasTag := lookupTag(ut.Tag(i), "json")
	s.hasAnyJSONTag = s.hasAnyJSONTag || hasTag
	if tag == "-" {

		return fieldV2{}, nil
	}
	if !field.Exported() && !field.Embedded() {
		if hasTag {

			return fieldV2{}, newUnsupportedError(fmt.Errorf("unsupported struct tag on unexported field `%s` found", field.Name()))
		}

		return fieldV2{}, nil
	}
	s.hasAnyJSONField = true
	if !field.Exported() && !isStruct(field.Type()) {

		return fieldV2{}, newUnsupportedError(fmt.Errorf("unsupported embedded field `%s` of unexported non-struct type found", field.Name()))
	}

	name, options := parseJSONTagV2(tag)
	return checkJSONTagV2(t, field, name, options, s)
}

func checkJSONTagV2(t types.Type, field *types.Var, name string, options []string, s *structState) (fieldV2, error) {
	f := fieldV2{
		field:   field,
		name:    name,
		hasName: name != "",
	}
	if name == "" {
		f.name = field.Name()
	}
	var errs []error
	quotedName := strings.HasPrefix(name, "'")
	switch {
	case quotedName:

		unquoted, n, ok := consumeTagOptionValue(name)
		if !ok || n != len(name) {
			errs = append(errs, newUnsupportedError(fmt.Errorf("unsupported JSON object name `%s` on field `%s` found", name, field.Name())))
			break
		}
		f.name = unquoted
		errs = append(errs, newVersionError(go127, fmt.Errorf("unsafe JSON object name `%s` on field `%s` found", name, field.Name())))
	case strings.ContainsAny(name, "\\'\"`"):

		errs = append(errs, newUnsupportedError(fmt.Errorf("unsupported JSON object name `%s` on field `%s` found", name, field.Name())))
	}
	if !utf8.ValidString(name) {
		errs = append(errs, newUnsupportedError(fmt.Errorf("unsupported JSON object name with invalid UTF-8 on field `%s` found", field.Name())))
	}

	if name == "-" {
		errs = append(errs, newVersionError(go126, fmt.Errorf("unsafe JSON object name `-` on field `%s` found", field.Name())))
	}

	if field.Embedded() && name == "" && !isStruct(field.Type()) {
		errs = append(errs, newUnsupportedError(fmt.Errorf("unsupported embedded field `%s` of non-struct type without JSON name found", field.Name())))
	}
	for _, option := range options {

		if value, ok := strings.CutPrefix(option, "format:"); ok {
			errs = append(errs, newVersionError(go127, fmt.Errorf("unsafe struct tag option `%s` on field `%s` found", option, field.Name())))
			if format, n, ok := consumeTagOptionValue(value); ok && n == len(value) && format != "" {
				f.formatOption, f.format = option, format
			}
		}

		if option == "string" && rejectsStringOptionV2(field.Type()) {
			errs = append(errs, newVersionError(go127, fmt.Errorf("unsafe struct tag option `%s` on field `%s` found", option, field.Name())))
		}
	}
	seenOptions, err := checkJSONTagOptionsV2(field.Name(), options)
	errs = append(errs, err)
	f.options = seenOptions

	if field.Embedded() && name == "" && isStruct(field.Type()) {
		f.embedded = allVersions
	}
	if seenOptions["inline"] || seenOptions["unknown"] {
		f.embedded |= go126
	}
	if seenOptions["embed"] {
		f.embedded |= go127
	}
	f.regular = allVersions &^ f.embedded
	if quotedName {
		f.regular &^= go127
	}

	var embedErrs [2]embedProblem
	for i, version := range []goVersions{go126, go127} {
		if f.embedded&version != 0 {
			embedErrs[i] = checkJSONEmbedV2(field.Type(), name, seenOptions, version)
		}
	}
	if embedErrs[0].err != nil && embedErrs[0].kind == embedErrs[1].kind {
		errs = append(errs, newUnsupportedError(fmt.Errorf("unsupported embedded field `%s` found: %w", field.Name(), embedErrs[0].err)))
	} else {
		for i, version := range []goVersions{go126, go127} {
			if embedErrs[i].err != nil {
				errs = append(errs, newVersionError(version, fmt.Errorf("unsafe embedded field `%s` found: %w", field.Name(), embedErrs[i].err)))
			}
		}
	}

	if _, ok := indirectType(field.Type()).Underlying().(*types.Struct); !ok && f.embedded != 0 {
		if conflict := s.fallbacks & f.embedded; conflict != 0 {
			errs = append(errs, newVersionsError(conflict, "embedded field `%s` found: only one map or jsontext.Value can be embedded in struct `%s`", field.Name(), t.String()))
		}
		s.fallbacks |= f.embedded
	}

	if !field.Exported() && f.regular != 0 && unexportedMethodsV2(field.Type(), seenOptions["omitzero"]) {
		errs = append(errs, newVersionsError(f.regular, "field `%s` of unexported type with methods for JSON encoding found", field.Name()))
	}

	if f.regular != 0 {
		if conflict := s.names[f.name] & f.regular; conflict != 0 {
			errs = append(errs, newVersionsError(conflict, "duplicate JSON object name `%s` in struct `%s` found", f.name, t.String()))
		}
		s.names[f.name] |= f.regular
	}
	return f, combineErrors(errs...)
}

func newVersionsError(versions goVersions, format string, a ...any) error {
	if versions == allVersions {
		return newUnsupportedError(fmt.Errorf("unsupported "+format, a...))
	}
	return newVersionError(versions, fmt.Errorf("unsafe "+format, a...))
}

func combineErrors(errs ...error) error {
	var first, other error
	var versions goVersions
	for _, err := range errs {
		if err == nil {
			continue
		}
		if isUnsupported(err) {
			return err
		}
		if first == nil {
			first = err
		}

		if ve, ok := errors.AsType[versionError](err); ok {
			versions |= ve.versions
			err = ve.other
		}
		if other == nil {
			other = err
		}
	}
	switch {
	case first == nil:
		return nil
	case versions == allVersions:
		return newUnsupportedError(fmt.Errorf("unsupported struct definition (rejected by all versions of encoding/json/v2) found: %w", first))
	case versions != 0:
		return versionError{err: demoteUnsupported(first), versions: versions, other: other}
	}
	return first
}

func unexportedMethodsV2(t types.Type, omitzero bool) bool {
	if p, ok := t.Underlying().(*types.Pointer); ok {
		t = p.Elem()
	}
	return implementsJSONMethods(t) || (omitzero && implementsIsZero(t))
}

func isUnsupported(err error) bool {
	_, ok := errors.AsType[unsupportedError](err)
	return ok
}

type demotedError struct {
	err error
}

func (d demotedError) Error() string {
	return d.err.Error()
}

func isDemoted(err error) bool {
	_, ok := errors.AsType[demotedError](err)
	return ok
}

func demoteUnsupported(err error) error {
	if isUnsupported(err) {
		return demotedError{err: err}
	}
	if ve, ok := errors.AsType[versionError](err); ok {
		return ve.err
	}
	return err
}

type goVersions uint8

const (
	go126 goVersions = 1 << iota
	go127
	allVersions = go126 | go127

	legacyV1      goVersions = 1 << 2
	allVersionsV1            = legacyV1 | allVersions
)

var versionsV1 = []goVersions{legacyV1, go126, go127}

type versionError struct {
	err      error
	versions goVersions

	other error
}

func (v versionError) Error() string {
	return v.err.Error()
}

func newVersionError(versions goVersions, err error) error {
	if ve, ok := errors.AsType[versionError](err); ok {
		err = ve.err
	}
	return versionError{err: err, versions: versions}
}

func jsonSafeMapKey(t types.Type, v2 bool) error {
	if implementsMarshaler(t, v2) || (v2 && isTimeDuration(t)) {
		return fmt.Errorf("unsafe type `%s` as map key found", t.String())
	}
	switch ut := t.Underlying().(type) {
	case *types.Basic:
		if ut.Info()&types.IsString > 0 && (t.String() == "encoding/json.Number" || v2) {
			return fmt.Errorf("unsafe type `%s` as map key found", t.String())
		}
		if ut.Info()&allowedMapKeyBasicTypes > 0 {
			return nil
		}

		if v2 && ut.Info()&types.IsFloat > 0 {
			return fmt.Errorf("unsafe type `%s` as map key found", t.String())
		}

		return newUnsupportedError(fmt.Errorf("unsupported type `%s` as map key found", t.String()))
	case *types.Interface:
		return fmt.Errorf("unsafe type `%s` as map key found", t.String())
	case *types.Array:

		if v2 && isByte(ut.Elem()) {
			return nil
		}
		return newUnsupportedError(fmt.Errorf("unsupported type `%s` as map key found", t.String()))
	case *types.Pointer:
		if !v2 {
			return newUnsupportedError(fmt.Errorf("unsupported type `%s` as map key found", t.String()))
		}

		return fmt.Errorf("unsafe type `%s` as map key found", t.String())
	default:

		return newUnsupportedError(fmt.Errorf("unsupported type `%s` as map key found", t.String()))
	}
}

var jsonTagOptionsV2 = []string{"case", "embed", "inline", "unknown", "omitzero", "omitempty", "string", "format"}

func checkJSONTagOptionsV2(fieldName string, options []string) (map[string]bool, error) {
	seen := map[string]bool{}
	var errs []error
	report := func(option string, versions goVersions, reason string) {
		if versions == allVersions {
			errs = append(errs, newUnsupportedError(fmt.Errorf("unsupported struct tag option `%s` on field `%s` found: %s", option, fieldName, reason)))
			return
		}
		errs = append(errs, newVersionError(versions, fmt.Errorf("unsafe struct tag option `%s` on field `%s` found: %s", option, fieldName, reason)))
	}
	wasFormat := false
	seenQuoted := map[string]bool{}
	for _, option := range options {

		if wasFormat {
			report(option, allVersions, "the `format` option must be specified last")
		}

		ident := ""
		if r, _ := utf8.DecodeRuneInString(option); r == '_' || unicode.IsLetter(r) {
			ident = option[:len(option)-len(strings.TrimLeftFunc(option, isLetterOrDigit))]
		}
		rest := option[len(ident):]

		switch ident {
		case "":

			value, n, ok := consumeTagOptionValue(option)
			switch {
			case !ok || n != len(option) || strings.TrimFunc(value, isLetterOrDigit) == "":
				report(option, allVersions, "malformed option")
			case seenQuoted[value]:
				report(option, allVersions, "duplicate option")
			default:
				report(option, go127, "malformed option")
			}
			seenQuoted[value] = true
			continue
		case "case":
			if rest != ":ignore" && rest != ":strict" {
				report(option, allVersions, "invalid value, only `case:ignore` and `case:strict` are supported")
			}
		case "format":

			value, hasValue := strings.CutPrefix(rest, ":")
			if !hasValue {
				report(option, allVersions, "missing value for `format`")
			} else if _, n, ok := consumeTagOptionValue(value); !ok || n != len(value) {
				report(option, allVersions, "malformed value for `format`")
			} else {
				wasFormat = true
			}
		default:
			if rest != "" {
				report(option, allVersions, "malformed option")
			}

			normalized := strings.ReplaceAll(strings.ToLower(ident), "_", "")
			if normalized != ident && slices.Contains(jsonTagOptionsV2, normalized) {
				versions := allVersions
				switch normalized {
				case "embed":
					versions = go127
				case "inline", "unknown":
					versions = go126
				}
				report(option, versions, fmt.Sprintf("invalid spelling of `%s`", normalized))
			}
		}

		if seen[ident] {
			report(option, allVersions, "duplicate option")
		}
		seen[ident] = true
	}
	return seen, combineErrors(errs...)
}

type embedProblem struct {
	kind embedProblemKind
	err  error
}

type embedProblemKind uint8

const (
	embedName embedProblemKind = iota + 1
	embedConflictingOptions
	embedOption
	embedMethods
	embedUnknownStruct
	embedKeyMethods
	embedType
)

func checkJSONEmbedV2(t types.Type, name string, options map[string]bool, version goVersions) embedProblem {
	if name != "" {
		return embedProblem{embedName, fmt.Errorf("JSON object name `%s` is not allowed", name)}
	}
	if version == go126 && options["inline"] && options["unknown"] {
		return embedProblem{embedConflictingOptions, fmt.Errorf("options `inline` and `unknown` can not be combined")}
	}
	for _, option := range jsonTagOptionsV2 {
		switch option {
		case "embed", "inline", "unknown":
			continue
		}
		if options[option] {
			return embedProblem{embedOption, fmt.Errorf("option `%s` is not allowed, only `embed` is supported", option)}
		}
	}

	t = indirectType(t)
	if isJSONTextValue(t) {
		return embedProblem{}
	}

	if implementsJSONMethods(t) {
		return embedProblem{embedMethods, fmt.Errorf("type `%s` must not implement marshal or unmarshal methods", t.String())}
	}
	switch ut := t.Underlying().(type) {
	case *types.Struct:
		if version == go126 && options["unknown"] {
			return embedProblem{embedUnknownStruct, fmt.Errorf("type `%s` must be a map with string key or jsontext.Value for option `unknown`", t.String())}
		}
		return embedProblem{}
	case *types.Map:
		if b, ok := ut.Key().Underlying().(*types.Basic); ok && b.Info()&types.IsString > 0 {
			if implementsJSONMethods(ut.Key()) {
				return embedProblem{embedKeyMethods, fmt.Errorf("map key type `%s` must not implement marshal or unmarshal methods", ut.Key().String())}
			}
			return embedProblem{}
		}
	}
	return embedProblem{embedType, fmt.Errorf("type `%s` must be a struct, a map with string key or jsontext.Value", t.String())}
}

func indirectType(t types.Type) types.Type {
	if p, ok := types.Unalias(t).(*types.Pointer); ok {
		return p.Elem()
	}
	return t
}

func formatSupportedGo126(t types.Type, format string) bool {
	t, ok := derefPointers(t)
	if !ok {
		return true
	}
	switch {
	case isNamedType(t, "time", "Time"):
		switch format {
		case "ANSIC", "UnixDate", "RubyDate", "RFC822", "RFC822Z", "RFC850", "RFC1123", "RFC1123Z",
			"RFC3339", "RFC3339Nano", "Kitchen", "Stamp", "StampMilli", "StampMicro", "StampNano",
			"DateTime", "DateOnly", "TimeOnly", "unix", "unixmilli", "unixmicro", "unixnano":
			return true
		}

		return strings.TrimFunc(format, isLetterOrDigit) != ""
	case isTimeDuration(t):
		switch format {
		case "units", "sec", "milli", "micro", "nano", "iso8601":
			return true
		}
		return false
	}
	if _, ok := t.Underlying().(*types.Interface); ok {
		return false
	}

	if implementsMarshaler(t, true) {
		return true
	}
	isBytesFormat := func(elem types.Type) bool {
		if !isByte(elem) {
			return false
		}
		switch format {
		case "base64", "base64url", "base32", "base32hex", "base16", "hex", "array":
			return true
		}
		return false
	}
	switch ut := t.Underlying().(type) {
	case *types.Basic:
		switch {
		case ut.Info()&types.IsFloat != 0:
			return format == "nonfinite"
		case ut.Info()&allowedBasicTypes != 0:
			return false
		}
	case *types.Slice:
		if isByte(ut.Elem()) {
			return isBytesFormat(ut.Elem())
		}
		return format == "emitnull" || format == "emitempty"
	case *types.Array:
		return isBytesFormat(ut.Elem())
	case *types.Map:
		return format == "emitnull" || format == "emitempty"
	case *types.Struct:
		return false
	}

	return true
}

func isJSONTextValue(t types.Type) bool {
	return isNamedType(t, "encoding/json/jsontext", "Value")
}

func formatOptionWithValue(tag string) (string, bool) {
	_, rest, found := strings.Cut(tag, ",")
	for found {
		if value, ok := strings.CutPrefix(rest, "format:"); ok {
			v, n, ok := consumeTagOptionValue(value)
			if ok && v != "" {
				return "format:" + value[:n], true
			}
			rest = value[n:]
		}
		_, rest, found = strings.Cut(rest, ",")
	}
	return "", false
}

func consumeTagOptionValue(in string) (value string, n int, ok bool) {
	i := strings.IndexByte(in, ',')
	if i < 0 {
		i = len(in)
	}

	switch r, _ := utf8.DecodeRuneInString(in); {
	case r == '_' || unicode.IsLetter(r):
		n := len(in) - len(strings.TrimLeftFunc(in, isLetterOrDigit))
		return in[:n], n, true
	case r == '\'':

		inEscape := false
		b := []byte{'"'}
		n := len("'")
		for len(in) > n {
			r, rn := utf8.DecodeRuneInString(in[n:])
			switch {
			case inEscape:
				if r == '\'' {
					b = b[:len(b)-1]
				}
				inEscape = false
			case r == '\\':
				inEscape = true
			case r == '"':
				b = append(b, '\\')
			case r == '\'':
				b = append(b, '"')
				n += len("'")
				out, err := strconv.Unquote(string(b))
				if err != nil {
					return "", i, false
				}
				return out, n, true
			}
			b = append(b, in[n:][:rn]...)
			n += rn
		}

		return "", i, false
	default:
		return "", i, false
	}
}

func isByte(t types.Type) bool {
	b, ok := types.Unalias(t).(*types.Basic)
	return ok && b.Kind() == types.Uint8
}

func isLetterOrDigit(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r)
}

func parseJSONTag(tag string) (string, []string) {
	name, rest, found := strings.Cut(tag, ",")
	if !found {
		return name, nil
	}
	return name, strings.Split(rest, ",")
}

func parseJSONTagV2(tag string) (string, []string) {
	n := strings.IndexByte(tag, ',')
	if n < 0 {
		n = len(tag)
	}
	if strings.HasPrefix(tag, "'") {
		if _, quoted, ok := consumeTagOptionValue(tag); ok && (quoted == len(tag) || tag[quoted] == ',') {
			n = quoted
		}
	}
	name := tag[:n]
	if n == len(tag) {
		return name, nil
	}
	rest := tag[n+len(","):]
	var options []string
	for {
		n := tagOptionLenV2(rest)
		options = append(options, rest[:n])
		if n == len(rest) {
			return name, options
		}
		rest = rest[n+len(","):]
	}
}

func tagOptionLenV2(in string) int {
	end := strings.IndexByte(in, ',')
	if end < 0 {
		return len(in)
	}
	quoted := strings.TrimPrefix(in, "format:")
	if !strings.HasPrefix(quoted, "'") {
		return end
	}
	_, n, ok := consumeTagOptionValue(quoted)
	n += len(in) - len(quoted)
	if ok && (n == len(in) || in[n] == ',') {
		return n
	}
	return end
}

func derefPointers(t types.Type) (elem types.Type, ok bool) {
	seen := map[types.Type]bool{}
	for {
		p, isPointer := t.Underlying().(*types.Pointer)
		if !isPointer {
			return t, true
		}
		if seen[t] {
			return t, false
		}
		seen[t] = true
		t = p.Elem()
	}
}

func isNumeric(t types.Type) bool {
	t, ok := derefPointers(t)
	if !ok {
		return true
	}
	b, ok := t.Underlying().(*types.Basic)
	return ok && b.Info()&(types.IsInteger|types.IsFloat) > 0
}

func rejectsStringOptionV2(t types.Type) bool {
	if isNumeric(t) {
		return false
	}
	t, _ = derefPointers(t)
	if _, ok := t.Underlying().(*types.Interface); ok || isNamedType(t, "time", "Time") {
		return true
	}
	return !implementsMarshaler(t, true)
}

func isStruct(t types.Type) bool {
	if p, ok := t.Underlying().(*types.Pointer); ok {
		t = p.Elem()
	}
	_, ok := t.Underlying().(*types.Struct)
	return ok
}

func isTimeDuration(t types.Type) bool {
	return isNamedType(t, "time", "Duration")
}

func isNamedType(t types.Type, pkgPath string, name string) bool {
	n, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return false
	}
	obj := n.Obj()
	return obj.Pkg() != nil && obj.Pkg().Path() == pkgPath && obj.Name() == name
}

func implementsMarshaler(t types.Type, ptrMethods bool) bool {
	if implementsMarshalerMethodSet(t) {
		return true
	}
	if !ptrMethods {
		return false
	}
	switch t.Underlying().(type) {
	case *types.Pointer, *types.Interface:
		return false
	}
	return implementsMarshalerMethodSet(types.NewPointer(t))
}

func implementsMarshalerMethodSet(t types.Type) bool {
	return types.Implements(t, textMarshalerInterface()) ||
		types.Implements(t, jsonMarshalerInterface()) ||
		types.Implements(t, textAppenderInterface()) ||
		implementsJSONMarshalerTo(t)
}

func implementsJSONMethods(t types.Type) bool {
	return implementsMarshalerMethodSet(t) || implementsUnmarshalerMethodSet(t) ||
		implementsMarshalerMethodSet(types.NewPointer(t)) || implementsUnmarshalerMethodSet(types.NewPointer(t))
}

func implementsUnmarshalerMethodSet(t types.Type) bool {
	return types.Implements(t, unmarshalerInterface("UnmarshalText")) ||
		types.Implements(t, unmarshalerInterface("UnmarshalJSON")) ||
		implementsJSONTextMethod(t, "UnmarshalJSONFrom", "Decoder")
}

func implementsIsZero(t types.Type) bool {
	isZeroer := types.NewInterfaceType([]*types.Func{
		types.NewFunc(token.NoPos, nil, "IsZero", types.NewSignatureType(
			nil, nil, nil, nil,
			types.NewTuple(types.NewVar(token.NoPos, nil, "", types.Typ[types.Bool])),
			false)),
	}, nil)
	isZeroer.Complete()
	return types.Implements(t, isZeroer) || types.Implements(types.NewPointer(t), isZeroer)
}

func textMarshalerInterface() *types.Interface {
	textMarshalerInterface := types.NewInterfaceType([]*types.Func{
		types.NewFunc(token.NoPos, nil, "MarshalText", types.NewSignatureType(
			nil, nil, nil, nil, types.NewTuple(
				types.NewVar(token.NoPos, nil, "text",
					types.NewSlice(
						types.Universe.Lookup("byte").Type())),
				types.NewVar(token.NoPos, nil, "err", types.Universe.Lookup("error").Type())),
			false)),
	}, nil)
	textMarshalerInterface.Complete()

	return textMarshalerInterface
}

func jsonMarshalerInterface() *types.Interface {
	textMarshalerInterface := types.NewInterfaceType([]*types.Func{
		types.NewFunc(token.NoPos, nil, "MarshalJSON", types.NewSignatureType(
			nil, nil, nil, nil, types.NewTuple(
				types.NewVar(token.NoPos, nil, "",
					types.NewSlice(
						types.Universe.Lookup("byte").Type())),
				types.NewVar(token.NoPos, nil, "", types.Universe.Lookup("error").Type())),
			false)),
	}, nil)
	textMarshalerInterface.Complete()

	return textMarshalerInterface
}

func textAppenderInterface() *types.Interface {
	byteSlice := types.NewSlice(types.Universe.Lookup("byte").Type())
	textAppenderInterface := types.NewInterfaceType([]*types.Func{
		types.NewFunc(token.NoPos, nil, "AppendText", types.NewSignatureType(
			nil, nil, nil,
			types.NewTuple(types.NewVar(token.NoPos, nil, "b", byteSlice)),
			types.NewTuple(
				types.NewVar(token.NoPos, nil, "", byteSlice),
				types.NewVar(token.NoPos, nil, "", types.Universe.Lookup("error").Type())),
			false)),
	}, nil)
	textAppenderInterface.Complete()

	return textAppenderInterface
}

func unmarshalerInterface(method string) *types.Interface {
	unmarshalerInterface := types.NewInterfaceType([]*types.Func{
		types.NewFunc(token.NoPos, nil, method, types.NewSignatureType(
			nil, nil, nil,
			types.NewTuple(types.NewVar(token.NoPos, nil, "", types.NewSlice(types.Universe.Lookup("byte").Type()))),
			types.NewTuple(types.NewVar(token.NoPos, nil, "", types.Universe.Lookup("error").Type())),
			false)),
	}, nil)
	unmarshalerInterface.Complete()

	return unmarshalerInterface
}

func implementsJSONMarshalerTo(t types.Type) bool {
	return implementsJSONTextMethod(t, "MarshalJSONTo", "Encoder")
}

func implementsJSONTextMethod(t types.Type, method string, typeName string) bool {
	obj, _, _ := types.LookupFieldOrMethod(t, false, nil, method)
	fn, ok := obj.(*types.Func)
	if !ok {
		return false
	}
	sig := fn.Signature()
	if sig.Params().Len() != 1 || sig.Results().Len() != 1 {
		return false
	}
	if !types.Identical(sig.Results().At(0).Type(), types.Universe.Lookup("error").Type()) {
		return false
	}
	ptr, ok := sig.Params().At(0).Type().(*types.Pointer)
	if !ok {
		return false
	}
	named, ok := types.Unalias(ptr.Elem()).(*types.Named)
	if !ok {
		return false
	}
	obj2 := named.Obj()
	return obj2.Pkg() != nil && obj2.Pkg().Path() == "encoding/json/jsontext" && obj2.Name() == typeName
}

type unsupported interface {
	unsupported()
}

var _ unsupported = unsupportedError{}

type unsupportedError struct {
	err error
}

func newUnsupportedError(err error) error {
	return unsupportedError{
		err: err,
	}
}

func (u unsupportedError) unsupported() {}

func (u unsupportedError) Error() string {
	return u.err.Error()
}

type noexported interface {
	noexported()
}

var _ noexported = noexportedError{}

type noexportedError struct {
	err error
}

func newNoexportedError(err error) error {
	return noexportedError{
		err: err,
	}
}

func (u noexportedError) noexported() {}

func (u noexportedError) Error() string {
	return u.err.Error()
}
