// Package promlinter ports github.com/yeya24/promlinter, which checks Prometheus metric names and help strings.
package promlinter

import (
	"fmt"
	"go/ast"
	"go/token"
	"slices"
	"strconv"
	"strings"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil/promlint"
	dto "github.com/prometheus/client_model/go"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

type setting struct {
	Strict            bool
	DisabledLintFuncs []string
}

type issue struct {
	Text   string
	Metric string
	Pos    token.Position
}

type metricFamilyWithPos struct {
	MetricFamily *dto.MetricFamily
	Pos          token.Position
}

func (m *metricFamilyWithPos) Labels() []string {
	var arr []string
	if len(m.MetricFamily.Metric) > 0 {
		for _, label := range m.MetricFamily.Metric[0].Label {
			if label.Value != nil {
				arr = append(arr,
					fmt.Sprintf("%s=%s",
						strings.Trim(*label.Name, `"`),
						strings.Trim(*label.Value, `"`)))
			} else {
				arr = append(arr, strings.Trim(*label.Name, `"`))
			}
		}
	}
	return arr
}

type visitor struct {
	fs      *token.FileSet
	metrics []metricFamilyWithPos
	issues  []issue
	strict  bool
}

type opt struct {
	namespace string
	subsystem string
	name      string

	help    string
	helpSet bool

	labels      []string
	constLabels map[string]string
}

func runLint(fs *token.FileSet, files []*ast.File, s setting) []issue {
	v := &visitor{
		fs:      fs,
		metrics: make([]metricFamilyWithPos, 0),
		issues:  make([]issue, 0),
		strict:  s.Strict,
	}

	for _, file := range files {
		ast.Walk(v, file)
	}

	for _, mfp := range v.metrics {
		problems, err := lintFamily(mfp.MetricFamily)
		if err != nil {
			panic(err)
		}

		for _, p := range problems {
			for _, disabledFunc := range s.DisabledLintFuncs {
				for _, pattern := range lintFuncText[disabledFunc] {
					if strings.Contains(p.Text, pattern) {
						goto END
					}
				}
			}

			v.issues = append(v.issues, issue{
				Pos:    mfp.Pos,
				Metric: p.Metric,
				Text:   p.Text,
			})

		END:
		}
	}

	return v.issues
}

const typeInNameText = "metric name should not include type"

var afterTypeInName = []string{"metric names should not contain ':'", "'snake_case' not 'camelCase'", "abbreviated units", "metric not unique"}

// lintFamily runs promlint and restores the client_golang v1.14 type-in-name rule, which flags every metric type named in the metric name, whatever the version linked in.
func lintFamily(mf *dto.MetricFamily) ([]promlint.Problem, error) {
	problems, err := promlint.NewWithMetricFamilies([]*dto.MetricFamily{mf}).Lint()
	if err != nil {
		return nil, err
	}
	legacy := legacyTypeInName(mf)
	out := make([]promlint.Problem, 0, len(problems)+len(legacy))
	placed := false
	for _, p := range problems {
		switch {
		case strings.Contains(p.Text, typeInNameText):
			continue
		case !placed && slices.ContainsFunc(afterTypeInName, func(t string) bool { return strings.Contains(p.Text, t) }):
			out = append(out, legacy...)
			placed = true
		}
		out = append(out, p)
	}
	if !placed {
		out = append(out, legacy...)
	}
	return out, nil
}

func legacyTypeInName(mf *dto.MetricFamily) []promlint.Problem {
	var problems []promlint.Problem
	n := strings.ToLower(mf.GetName())
	for _, t := range []dto.MetricType{dto.MetricType_COUNTER, dto.MetricType_GAUGE, dto.MetricType_SUMMARY, dto.MetricType_HISTOGRAM, dto.MetricType_GAUGE_HISTOGRAM} {
		name := strings.ToLower(t.String())
		if strings.Contains(n, "_"+name+"_") || strings.HasSuffix(n, "_"+name) {
			problems = append(problems, promlint.Problem{Metric: mf.GetName(), Text: fmt.Sprintf("%s '%s'", typeInNameText, name)})
		}
	}
	return problems
}

func (v *visitor) Visit(n ast.Node) ast.Visitor {
	if n == nil {
		return v
	}

	switch t := n.(type) {
	case *ast.CallExpr:
		return v.parseCallerExpr(t)

	case *ast.SendStmt:
		return v.parseSendMetricChanExpr(t)

	default:
	}

	return v
}

func (v *visitor) addMetric(mfp *metricFamilyWithPos) {
	for _, m := range v.metrics {
		if mfp.MetricFamily.String() == m.MetricFamily.String() {
			return
		}
	}

	v.metrics = append(v.metrics, *mfp)
}

func (v *visitor) parseCallerExpr(call *ast.CallExpr) ast.Visitor {
	var (
		metricType dto.MetricType
		methodName string
		ok         bool
	)

	switch stmt := call.Fun.(type) {

	case *ast.Ident:
		if stmt.Name == "NewCounterFunc" {
			return v.parseOpts(call.Args, dto.MetricType_COUNTER)
		}

		if stmt.Name == "NewGaugeFunc" {
			return v.parseOpts(call.Args, dto.MetricType_GAUGE)
		}

		if metricType, ok = metricsType[stmt.Name]; !ok {
			return v
		}

		methodName = stmt.Name

	case *ast.SelectorExpr:
		if stmt.Sel.Name == "NewCounterFunc" {
			return v.parseOpts(call.Args, dto.MetricType_COUNTER)
		}

		if stmt.Sel.Name == "NewGaugeFunc" {
			return v.parseOpts(call.Args, dto.MetricType_GAUGE)
		}

		if stmt.Sel.Name == "NewFamilyGenerator" && len(call.Args) == 5 {
			return v.parseKSMMetrics(call.Args[0], call.Args[1], call.Args[2])
		}

		if metricType, ok = metricsType[stmt.Sel.Name]; !ok {
			return v
		}

		methodName = stmt.Sel.Name

	default:
		return v
	}

	argNum := 1
	if strings.HasSuffix(methodName, "Vec") {
		argNum = 2
	}
	if len(call.Args) < argNum && v.strict {
		v.issues = append(v.issues, issue{
			Pos:    v.fs.Position(call.Pos()),
			Metric: "",
			Text:   fmt.Sprintf("%s should have at least %d arguments", methodName, argNum),
		})
		return v
	}

	if len(call.Args) == 0 {
		return v
	}

	return v.parseOpts(call.Args, metricType)
}

func (v *visitor) parseOpts(optArgs []ast.Expr, metricType dto.MetricType) ast.Visitor {
	optsPosition := v.fs.Position(optArgs[0].Pos())
	opts := v.parseOptsExpr(optArgs[0])

	var metric *dto.Metric
	if len(optArgs) > 1 {
		if labelOpts := v.parseOptsExpr(optArgs[1]); labelOpts != nil && len(labelOpts.labels) > 0 {
			metric = &dto.Metric{}
			for idx := range labelOpts.labels {
				metric.Label = append(metric.Label,
					&dto.LabelPair{
						Name: &labelOpts.labels[idx],
					})
			}
		}
	}

	if opts == nil {
		return v
	}

	currentMetric := dto.MetricFamily{
		Type: &metricType,
	}

	if !opts.helpSet {
		currentMetric.Help = nil
	} else {
		currentMetric.Help = &opts.help
	}

	if metric != nil {
		currentMetric.Metric = append(currentMetric.Metric, metric)
	}

	metricName := prometheus.BuildFQName(opts.namespace, opts.subsystem, opts.name)
	if metricName == "" {
		return v
	}
	currentMetric.Name = &metricName

	v.addMetric(&metricFamilyWithPos{MetricFamily: &currentMetric, Pos: optsPosition})
	return v
}

func (v *visitor) parseKSMMetrics(nameArg ast.Node, helpArg ast.Node, metricTypeArg ast.Node) ast.Visitor {
	optsPosition := v.fs.Position(nameArg.Pos())
	currentMetric := dto.MetricFamily{}
	name, ok := v.parseValue("name", nameArg)
	if !ok {
		return v
	}
	currentMetric.Name = &name

	help, ok := v.parseValue("help", helpArg)
	if !ok {
		return v
	}
	currentMetric.Help = &help

	switch stmt := metricTypeArg.(type) {
	case *ast.SelectorExpr:
		if metricType, ok := metricsType[stmt.Sel.Name]; !ok {
			return v
		} else {
			currentMetric.Type = &metricType
		}
	}

	v.addMetric(&metricFamilyWithPos{MetricFamily: &currentMetric, Pos: optsPosition})

	return v
}

func (v *visitor) parseSendMetricChanExpr(chExpr *ast.SendStmt) ast.Visitor {
	var (
		ok             bool
		requiredArgNum int
		methodName     string
		metricType     dto.MetricType
	)

	call, ok := chExpr.Value.(*ast.CallExpr)
	if !ok {
		return v
	}

	switch stmt := call.Fun.(type) {
	case *ast.Ident:
		if requiredArgNum, ok = constMetricArgNum[stmt.Name]; !ok {
			return v
		}
		methodName = stmt.Name

	case *ast.SelectorExpr:
		if requiredArgNum, ok = constMetricArgNum[stmt.Sel.Name]; !ok {
			return v
		}
		methodName = stmt.Sel.Name
	}

	if len(call.Args) < requiredArgNum && v.strict {
		v.issues = append(v.issues, issue{
			Metric: "",
			Pos:    v.fs.Position(call.Pos()),
			Text:   fmt.Sprintf("%s should have at least %d arguments", methodName, requiredArgNum),
		})
		return v
	}

	if len(call.Args) == 0 {
		return v
	}

	descCall := v.parseConstMetricOptsExpr(call.Args[0])
	if descCall == nil {
		return v
	}

	metric := &dto.MetricFamily{
		Name: descCall.name,
		Help: descCall.help,
	}

	if len(descCall.labels) > 0 {
		m := &dto.Metric{}
		for idx := range descCall.labels {
			m.Label = append(m.Label,
				&dto.LabelPair{
					Name: &descCall.labels[idx],
				})
		}

		for idx := range descCall.constLabels {
			m.Label = append(m.Label,
				&dto.LabelPair{
					Name:  &descCall.constLabels[idx][0],
					Value: &descCall.constLabels[idx][1],
				})
		}

		metric.Metric = append(metric.Metric, m)
	}

	switch methodName {
	case "MustNewConstMetric", "NewLazyConstMetric":
		switch t := call.Args[1].(type) {
		case *ast.Ident:
			metric.Type = getConstMetricType(t.Name)
		case *ast.SelectorExpr:
			metric.Type = getConstMetricType(t.Sel.Name)
		}

	case "MustNewHistogram":
		metricType = dto.MetricType_HISTOGRAM
		metric.Type = &metricType
	case "MustNewSummary":
		metricType = dto.MetricType_SUMMARY
		metric.Type = &metricType
	}

	v.addMetric(&metricFamilyWithPos{MetricFamily: metric, Pos: v.fs.Position(call.Pos())})
	return v
}

func (v *visitor) parseOptsExpr(n ast.Node) *opt {
	switch stmt := n.(type) {
	case *ast.CompositeLit:
		return v.parseCompositeOpts(stmt)

	case *ast.Ident:
		if stmt.Obj != nil {
			if decl, ok := stmt.Obj.Decl.(*ast.AssignStmt); ok && len(decl.Rhs) > 0 {
				if t, ok := decl.Rhs[0].(*ast.CompositeLit); ok {
					return v.parseCompositeOpts(t)
				}
			}
		}

	case *ast.UnaryExpr:
		return v.parseOptsExpr(stmt.X)
	}

	return nil
}

func (v *visitor) parseCompositeOpts(stmt *ast.CompositeLit) *opt {
	metricOption := &opt{}

	for _, elt := range stmt.Elts {

		label, ok := elt.(*ast.BasicLit)
		if ok {
			metricOption.labels = append(metricOption.labels, strings.Trim(label.Value, `"`))
			continue
		}

		kvExpr, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			continue
		}

		if key, ok := kvExpr.Key.(*ast.BasicLit); ok {

			if metricOption.constLabels == nil {
				metricOption.constLabels = map[string]string{}
			}

			switch val := kvExpr.Value.(type) {
			case *ast.BasicLit:
				metricOption.constLabels[key.Value] = val.Value

			default:
				metricOption.constLabels[key.Value] = "?"
			}

			continue
		}

		object, ok := kvExpr.Key.(*ast.Ident)
		if !ok {
			continue
		}

		if _, ok := validOptsFields[object.Name]; !ok {
			continue
		}

		stringLiteral, ok := v.parseValue(object.Name, kvExpr.Value)
		if !ok {
			return nil
		}

		switch object.Name {
		case "Namespace":
			metricOption.namespace = stringLiteral
		case "Subsystem":
			metricOption.subsystem = stringLiteral
		case "Name":
			metricOption.name = stringLiteral
		case "Help":
			metricOption.help = stringLiteral
			metricOption.helpSet = true
		}
	}

	return metricOption
}

func (v *visitor) parseValue(object string, n ast.Node) (string, bool) {

	switch t := n.(type) {

	case *ast.BasicLit:
		if t.Kind == token.STRING {
			return mustUnquote(t.Value), true
		}

		return "", false

	case *ast.Ident:
		if t.Obj == nil {
			return "", false
		}

		switch vs := t.Obj.Decl.(type) {

		case *ast.ValueSpec:
			return v.parseValue(object, vs)

		case *ast.AssignStmt:
			return "", false

		default:
			return "", false
		}

	case *ast.ValueSpec:
		if len(t.Values) == 0 {
			return "", false
		}

		return v.parseValue(object, t.Values[0])

	case *ast.BinaryExpr:
		if t.Op == token.ADD {
			x, ok := v.parseValue(object, t.X)
			if !ok {
				return "", false
			}

			y, ok := v.parseValue(object, t.Y)
			if !ok {
				return "", false
			}

			return x + y, true
		}

	case *ast.CallExpr:
		return v.parseValueCallExpr(object, t)

	default:
		if v.strict {
			v.issues = append(v.issues, issue{
				Pos:    v.fs.Position(n.Pos()),
				Metric: "",
				Text:   fmt.Sprintf("parsing %s with type %T is not supported", object, t),
			})
		}
	}

	return "", false
}

func (v *visitor) parseValueCallExpr(object string, call *ast.CallExpr) (string, bool) {
	var (
		methodName string
		namespace  string
		subsystem  string
		name       string
		ok         bool
	)
	switch expr := call.Fun.(type) {
	case *ast.SelectorExpr:
		methodName = expr.Sel.Name
	case *ast.Ident:
		methodName = expr.Name
	default:
		return "", false
	}

	if methodName == "BuildFQName" && len(call.Args) == 3 {
		namespace, ok = v.parseValue("namespace", call.Args[0])
		if !ok {
			return "", false
		}
		subsystem, ok = v.parseValue("subsystem", call.Args[1])
		if !ok {
			return "", false
		}
		name, ok = v.parseValue("name", call.Args[2])
		if !ok {
			return "", false
		}
		return prometheus.BuildFQName(namespace, subsystem, name), true
	}

	if v.strict {
		v.issues = append(v.issues, issue{
			Metric: "",
			Pos:    v.fs.Position(call.Pos()),
			Text:   fmt.Sprintf("parsing %s with function %s is not supported", object, methodName),
		})
	}

	return "", false
}

func (v *visitor) parseConstMetricOptsExpr(n ast.Node) *descCallExpr {
	switch stmt := n.(type) {
	case *ast.CallExpr:
		return v.parseNewDescCallExpr(stmt)

	case *ast.Ident:
		if stmt.Obj != nil {
			switch t := stmt.Obj.Decl.(type) {
			case *ast.AssignStmt:
				if len(t.Rhs) > 0 {
					if call, ok := t.Rhs[0].(*ast.CallExpr); ok {
						return v.parseNewDescCallExpr(call)
					}
				}
			case *ast.ValueSpec:
				if len(t.Values) > 0 {
					if call, ok := t.Values[0].(*ast.CallExpr); ok {
						return v.parseNewDescCallExpr(call)
					}
				}
			}

			if v.strict {
				v.issues = append(v.issues, issue{
					Pos:    v.fs.Position(stmt.Pos()),
					Metric: "",
					Text:   fmt.Sprintf("parsing desc of type %T is not supported", stmt.Obj.Decl),
				})
			}
		}

	default:
		if v.strict {
			v.issues = append(v.issues, issue{
				Pos:    v.fs.Position(stmt.Pos()),
				Metric: "",
				Text:   fmt.Sprintf("parsing desc of type %T is not supported", stmt),
			})
		}
	}

	return nil
}

type descCallExpr struct {
	name, help  *string
	labels      []string
	constLabels [][2]string
}

func (v *visitor) parseNewDescCallExpr(call *ast.CallExpr) *descCallExpr {
	var (
		help string
		name string
		ok   bool
	)

	switch expr := call.Fun.(type) {
	case *ast.Ident:
		if expr.Name != "NewDesc" {
			if v.strict {
				v.issues = append(v.issues, issue{
					Pos:    v.fs.Position(expr.Pos()),
					Metric: "",
					Text:   fmt.Sprintf("parsing desc with function %s is not supported", expr.Name),
				})
			}
			return nil
		}
	case *ast.SelectorExpr:
		if expr.Sel.Name != "NewDesc" {
			if v.strict {
				v.issues = append(v.issues, issue{
					Pos:    v.fs.Position(expr.Sel.Pos()),
					Metric: "",
					Text:   fmt.Sprintf("parsing desc with function %s is not supported", expr.Sel.Name),
				})
			}
			return nil
		}
	default:
		if v.strict {
			v.issues = append(v.issues, issue{
				Pos:    v.fs.Position(expr.Pos()),
				Metric: "",
				Text:   fmt.Sprintf("parsing desc of %T is not supported", expr),
			})
		}
		return nil
	}

	if len(call.Args) < 4 && v.strict {
		v.issues = append(v.issues, issue{
			Metric: "",
			Pos:    v.fs.Position(call.Pos()),
			Text:   "NewDesc should have at least 4 args",
		})
		return nil
	}

	name, ok = v.parseValue("fqName", call.Args[0])
	if !ok {
		return nil
	}

	help, ok = v.parseValue("help", call.Args[1])
	if !ok {
		return nil
	}

	res := &descCallExpr{
		name: &name,
		help: &help,
	}

	if x, ok := call.Args[2].(*ast.CompositeLit); ok {
		opt := v.parseCompositeOpts(x)
		if opt == nil {
			return nil
		}

		res.labels = opt.labels
	}

	if x, ok := call.Args[3].(*ast.CompositeLit); ok {
		opt := v.parseCompositeOpts(x)
		if opt == nil {
			return nil
		}

		for k, v := range opt.constLabels {
			res.constLabels = append(res.constLabels, [2]string{k, v})
		}
	}

	return res
}

func mustUnquote(str string) string {
	stringLiteral, err := strconv.Unquote(str)
	if err != nil {
		panic(err)
	}

	return stringLiteral
}

func getConstMetricType(name string) *dto.MetricType {
	metricType := dto.MetricType_UNTYPED
	switch name {
	case "CounterValue":
		metricType = dto.MetricType_COUNTER
	case "GaugeValue":
		metricType = dto.MetricType_GAUGE
	}

	return &metricType
}

var metricsType = map[string]dto.MetricType{
	"Counter":         dto.MetricType_COUNTER,
	"NewCounter":      dto.MetricType_COUNTER,
	"NewCounterVec":   dto.MetricType_COUNTER,
	"Gauge":           dto.MetricType_GAUGE,
	"NewGauge":        dto.MetricType_GAUGE,
	"NewGaugeVec":     dto.MetricType_GAUGE,
	"NewHistogram":    dto.MetricType_HISTOGRAM,
	"NewHistogramVec": dto.MetricType_HISTOGRAM,
	"NewSummary":      dto.MetricType_SUMMARY,
	"NewSummaryVec":   dto.MetricType_SUMMARY,
}

var constMetricArgNum = map[string]int{
	"MustNewConstMetric": 3,
	"MustNewHistogram":   4,
	"MustNewSummary":     4,
	"NewLazyConstMetric": 3,
}

var validOptsFields = map[string]bool{
	"Name":      true,
	"Namespace": true,
	"Subsystem": true,
	"Help":      true,
}

var lintFuncText = map[string][]string{
	"Help":                     {"no help text"},
	"MetricUnits":              {"use base unit"},
	"Counter":                  {"counter metrics should"},
	"HistogramSummaryReserved": {"non-histogram", "non-summary"},
	"MetricTypeInName":         {"metric name should not include type"},
	"ReservedChars":            {"metric names should not contain ':'"},
	"CamelCase":                {"'snake_case' not 'camelCase'"},
	"lintUnitAbbreviations":    {"metric names should not contain abbreviated units"},
}

// Analyzer is promlinter with golangci-lint's default settings.
var Analyzer = New(typedapi.PromlinterSettings{})

// Configure builds the analyzer from the linters.settings.promlinter entries of the configuration.
func Configure(m map[string]any) (*analysis.Analyzer, error) {
	s, err := typedapi.DecodePromlinter(m)
	if err != nil {
		return nil, fmt.Errorf("promlinter settings: %w", err)
	}
	return New(s), nil
}

// New returns the promlinter analyzer for s, reporting with golangci-lint's message text.
func New(s typedapi.PromlinterSettings) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "promlinter",
		Doc:  "Check Prometheus metrics naming via promlint.",
		Run: func(pass *analysis.Pass) (any, error) {
			for _, is := range runLint(pass.Fset, pass.Files, setting{Strict: s.Strict, DisabledLintFuncs: s.DisabledLinters}) {
				pass.Report(analysis.Diagnostic{Pos: pos(pass, is.Pos), Message: fmt.Sprintf("Metric: %v Error: %v", is.Metric, is.Text)})
			}
			return nil, nil
		},
	}
}

func pos(pass *analysis.Pass, p token.Position) token.Pos {
	for _, f := range pass.Files {
		if tf := pass.Fset.File(f.Pos()); tf != nil && tf.Name() == p.Filename {
			return tf.Pos(p.Offset)
		}
	}
	return token.NoPos
}
