package main

import (
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const analysisPath = "golang.org/x/tools/go/analysis"

func (p *port) analyzerVar() string {
	if p.host.kind == "named" && p.host.expr == "Analyzer" {
		return "Analyzer"
	}
	if p.upstream.declares("Analyzer") {
		return "Default"
	}
	return "Analyzer"
}

func (p *port) settings() error {
	if p.host.kind == "named" && p.host.expr == "Analyzer" {
		return nil
	}
	h := p.host
	imports := map[string]string{"analysis": analysisPath}
	for name, path := range h.imports {
		imports[name] = path
	}
	v := p.analyzerVar()
	var b strings.Builder
	switch h.kind {
	case "named":
		fmt.Fprintf(&b, "// %s is the upstream analyzer under the name golangci-lint gives it.\nvar %s = named(%q, %s)\n\n", v, v, p.name, h.expr)
		b.WriteString("func named(name string, a *analysis.Analyzer) *analysis.Analyzer {\n\tif a.Name == name {\n\t\treturn a\n\t}\n\tc := *a\n\tc.Name = name\n\treturn &c\n}\n\n")
	case "configurable":
		imports["typedapi"] = typedapi
		fmt.Fprintf(&b, "// %s is %s with golangci-lint's default settings.\nvar %s = %s(%s{})\n\n", v, p.name, v, h.fn, h.settings)
		fmt.Fprintf(&b, "// Configure builds the analyzer from a linters.settings.%s entry, as the hosted one reads it.\n", p.name)
		fmt.Fprintf(&b, "func Configure(m map[string]any) (*analysis.Analyzer, error) {\n\ts, err := typedapi.DecodeSettings[%s](%q, m)\n\tif err != nil {\n\t\treturn nil, err\n\t}\n\treturn %s(s), nil\n}\n\n", h.settings, p.name, h.fn)
	case "checked":
		imports["typedapi"], imports["fmt"] = typedapi, "fmt"
		fmt.Fprintf(&b, "// %s is %s with golangci-lint's default settings.\nvar %s = defaults()\n\n", v, p.name, v)
		fmt.Fprintf(&b, "func defaults() *analysis.Analyzer {\n\ta, err := %s(%s{})\n\tif err != nil {\n\t\tpanic(fmt.Sprintf(\"%s: default settings: %%v\", err))\n\t}\n\treturn a\n}\n\n", h.fn, h.settings, p.name)
		fmt.Fprintf(&b, "// Configure builds the analyzer from a linters.settings.%s entry, as the hosted one reads it.\n", p.name)
		fmt.Fprintf(&b, "func Configure(m map[string]any) (*analysis.Analyzer, error) {\n\ts, err := typedapi.DecodeSettings[%s](%q, m)\n\tif err != nil {\n\t\treturn nil, err\n\t}\n\ta, err := %s(s)\n\tif err != nil {\n\t\treturn nil, fmt.Errorf(\"%s settings: %%w\", err)\n\t}\n\treturn a, nil\n}\n\n", h.settings, p.name, h.fn, p.name)
	}
	if h.or {
		b.WriteString("func or(b *bool, def bool) bool {\n\tif b == nil {\n\t\treturn def\n\t}\n\treturn *b\n}\n\n")
	}
	for _, d := range h.decls {
		b.WriteString(d + "\n\n")
	}
	body := b.String()
	var names []string
	for name := range imports {
		if strings.Contains(body, name+".") {
			names = append(names, name)
		}
	}
	sort.Slice(names, func(i, j int) bool { return imports[names[i]] < imports[names[j]] })
	var head strings.Builder
	fmt.Fprintf(&head, "package %s\n\nimport (\n", p.upstream.pkg)
	for group := range 3 {
		for _, name := range names {
			if importGroup(imports[name]) != group {
				continue
			}
			spec := strconv.Quote(imports[name])
			if base := filepath.Base(imports[name]); base != name {
				spec = name + " " + spec
			}
			head.WriteString("\t" + spec + "\n")
		}
		head.WriteString("\n")
	}
	head.WriteString(")\n\n")
	src, err := format.Source([]byte(head.String() + body))
	if err != nil {
		return fmt.Errorf("vxc.go does not parse: %w\n%s", err, head.String()+body)
	}
	return os.WriteFile(filepath.Join(p.target, "vxc.go"), src, 0o644)
}

func importGroup(p string) int {
	first, _, _ := strings.Cut(p, "/")
	switch {
	case strings.HasPrefix(p, vxcLint):
		return 2
	case strings.Contains(first, "."):
		return 1
	}
	return 0
}
