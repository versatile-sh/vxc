package conformance

import "strings"

func vl(name, category, rule, summary string, files ...string) gen {
	return gen{name: rule + "/" + name, tool: "vxlint", peers: "vlint", category: category, tags: "vlint " + rule, rules: rule, summary: summary,
		files: append([]string{"go.mod", gomod("example.com/m")}, files...)}
}

var records = strings.NewReplacer("{A}", "AD"+"R", "{a}", "ad"+"r")

const pkgDoc = "// Package m is a fixture.\npackage m\n\n"

func vlintScenarios() []gen {
	return concat(docCommentScenarios(), clockSeamScenarios(), envRootScenarios(), adrRefScenarios(), layoutScenarios())
}

func docCommentScenarios() []gen {
	cases := []struct{ name, category, src, summary string }{
		{"func-missing", Finding, pkgDoc + "func F() {}\n", "an exported function without a doc comment"},
		{"func-documented", Success, pkgDoc + "// F does nothing.\nfunc F() {}\n", "an exported function with a one-line doc comment"},
		{"func-two-lines", Success, pkgDoc + "// F does nothing,\n// on purpose.\nfunc F() {}\n", "a two-line doc comment is the limit"},
		{"func-three-lines", Finding, pkgDoc + "// F does nothing,\n// on purpose,\n// always.\nfunc F() {}\n", "a three-line doc comment is too long"},
		{"func-block-doc", Success, pkgDoc + "/* F does nothing. */\nfunc F() {}\n", "a block doc comment is accepted"},
		{"func-blank-line", Finding, pkgDoc + "// F does nothing.\n\nfunc F() {}\n", "a comment separated from the function by a blank line"},
		{"unexported-func", Success, pkgDoc + "func f() {}\n\nvar _ = f\n", "an unexported function needs no doc comment"},
		{"unexported-func-documented", Finding, pkgDoc + "// f does nothing.\nfunc f() {}\n\nvar _ = f\n", "a comment on an unexported function is reported"},
		{"type-missing", Finding, pkgDoc + "type T struct{}\n", "an exported type without a doc comment"},
		{"type-documented", Success, pkgDoc + "// T is empty.\ntype T struct{}\n", "an exported type with a doc comment"},
		{"type-group", Finding, pkgDoc + "type (\n\t// A is a.\n\tA int\n\tB int\n)\n", "a type group where one type has no doc"},
		{"type-group-doc", Finding, pkgDoc + "// The types.\ntype (\n\tA int\n\tB int\n)\n", "a group doc does not document the types of a type group"},
		{"generic-type", Finding, pkgDoc + "type L[T any] []T\n", "an exported generic type without a doc comment"},
		{"alias", Finding, pkgDoc + "type A = int\n", "an exported alias without a doc comment"},
		{"const-missing", Finding, pkgDoc + "const C = 1\n", "an exported const without a doc comment"},
		{"const-group-doc", Success, pkgDoc + "// The limits.\nconst (\n\tA = 1\n\tB = 2\n)\n", "a const group under one group doc"},
		{"const-group-no-doc", Finding, pkgDoc + "const (\n\tA = 1\n\tB = 2\n)\n", "a const group without any doc"},
		{"const-group-mixed", Finding, pkgDoc + "const (\n\t// A is one.\n\tA = 1\n\tB = 2\n)\n", "a const group where one const has a doc and one has not"},
		{"const-trailing", Finding, pkgDoc + "// The limits.\nconst (\n\tA = 1 // one\n)\n", "a trailing comment in a const group"},
		{"var-missing", Finding, pkgDoc + "var V = 1\n", "an exported var without a doc comment"},
		{"var-multi", Finding, pkgDoc + "var A, b = 1, 2\n", "a var spec that declares one exported and one unexported name"},
		{"method-missing", Finding, pkgDoc + "// T is a type.\ntype T struct{}\n\nfunc (T) M() {}\n", "an exported method without a doc comment"},
		{"method-unexported-type", Success, pkgDoc + "type t struct{}\n\nfunc (t) M() {}\n\nvar _ = t{}\n", "an exported method of an unexported type"},
		{"field-comment", Success, pkgDoc + "// T is a type.\ntype T struct {\n\t// A is a field.\n\tA int\n}\n", "a doc comment on a struct field is allowed"},
		{"field-trailing", Finding, pkgDoc + "// T is a type.\ntype T struct {\n\tA int // a field\n}\n", "a trailing comment on a struct field"},
		{"interface-method", Success, pkgDoc + "// I is an interface.\ntype I interface {\n\t// M does.\n\tM()\n}\n", "a doc comment on an interface method is allowed"},
		{"inline-body", Finding, pkgDoc + "// F does.\nfunc F() int {\n\t// one\n\treturn 1\n}\n", "a comment inside a function body"},
		{"trailing-body", Finding, pkgDoc + "// F does.\nfunc F() int {\n\treturn 1 // one\n}\n", "a trailing comment in a function body"},
		{"block-body", Finding, pkgDoc + "// F does.\nfunc F() int {\n\t/* one */\n\treturn 1\n}\n", "a block comment in a function body"},
		{"end-of-file", Finding, pkgDoc + "// F does.\nfunc F() {}\n\n// the end\n", "a comment at the end of the file"},
		{"commented-out", Finding, pkgDoc + "// F does.\nfunc F() {}\n\n// func G() {}\n", "commented-out code"},
		{"todo", Finding, pkgDoc + "// F does.\nfunc F() {\n\t// TODO: something\n}\n", "a TODO comment"},
		{"go-generate", Success, pkgDoc + "//go:generate echo hi\n\n// F does.\nfunc F() {}\n", "a go:generate directive is not a comment"},
		{"go-noinline", Success, pkgDoc + "// F does.\n//\n//go:noinline\nfunc F() {}\n", "a go:noinline directive after the doc comment"},
		{"go-embed", Success, pkgDoc + "import _ \"embed\"\n\n// S is a file.\n//\n//go:embed x.txt\nvar S string\n", "a go:embed directive"},
		{"line-directive", Success, pkgDoc + "// F does.\nfunc F() {}\n\n//line a.go:1\nvar _ = 1\n", "a //line directive"},
		{"nolint-directive", Success, pkgDoc + "// F does.\nfunc F() {} //nolint:errcheck\n", "a //nolint directive"},
		{"copyright", Success, "// Copyright 2026 The Authors.\n\n" + pkgDoc + "// F does.\nfunc F() {}\n", "a copyright header before the package doc is allowed"},
		{"package-doc-missing", Success, "package m\n\n// F does.\nfunc F() {}\n", "a package without a package doc"},
		{"package-doc-long", Finding, "// Package m is a fixture,\n// and more,\n// and more.\npackage m\n", "a three-line package doc"},
		{"deprecated", Success, pkgDoc + "// F does.\n// Deprecated: use G.\nfunc F() {}\n", "a doc comment with a Deprecated line"},
		{"empty-line", Success, pkgDoc + "// F does.\n//\nfunc F() {}\n", "a doc comment with an empty second line"},
		{"main-package", Finding, "// Command x is a tool.\npackage main\n\nfunc main() {}\n\nfunc Run() {}\n", "an exported function in a main package"},
		{"struct-literal", Finding, pkgDoc + "// V is a value.\nvar V = struct{ A int }{\n\tA: 1, // one\n}\n", "a trailing comment in a composite literal"},
	}
	var out []gen
	for _, c := range cases {
		files := []string{"a.go", c.src}
		if c.name == "go-embed" {
			files = append(files, "x.txt", "hi\n")
		}
		out = append(out, vl(c.name, c.category, "doc-comment", c.summary, files...))
	}
	out = append(out,
		vl("test-file-missing", Success, "doc-comment", "an exported function in a test file needs no doc comment", "a.go", pkgDoc, "a_test.go", "package m\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) {}\n\nfunc Helper() {}\n"),
		vl("test-file-inline", Finding, "doc-comment", "an inline comment in a test file", "a.go", pkgDoc, "a_test.go", "package m\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) {\n\t// check\n}\n"),
		vl("example-output", Success, "doc-comment", "the Output comment of an example", "a.go", pkgDoc+"// F returns one.\nfunc F() int { return 1 }\n", "a_test.go", "package m\n\nimport \"fmt\"\n\nfunc ExampleF() {\n\tfmt.Println(F())\n\t// Output: 1\n}\n"),
		vl("example-unordered", Success, "doc-comment", "the Unordered output comment of an example", "a.go", pkgDoc+"// F returns one.\nfunc F() int { return 1 }\n", "a_test.go", "package m\n\nimport \"fmt\"\n\nfunc ExampleF() {\n\tfmt.Println(F())\n\t// Unordered output: 1\n}\n"),
		vl("generated", Success, "doc-comment", "a generated file is skipped", "a.go", pkgDoc, "b.go", "// Code generated by gen. DO NOT EDIT.\n\npackage m\n\nfunc F() {} // x\n"),
		vl("cgo-preamble", Success, "doc-comment", "a cgo preamble is not a comment", "a.go", pkgDoc+"// #include <stdlib.h>\nimport \"C\"\n\n// F frees.\nfunc F() { C.free(nil) }\n"),
		vl("build-tag", Success, "doc-comment", "a //go:build line is not a comment", "a.go", "//go:build linux\n\n"+pkgDoc+"// F does.\nfunc F() {}\n"),
		vl("internal-package", Finding, "doc-comment", "an exported function in an internal package", "a.go", pkgDoc, "internal/x/x.go", "// Package x is internal.\npackage x\n\nfunc F() {}\n"),
		vl("two-packages", Finding, "doc-comment", "findings in two packages", "a.go", pkgDoc+"func F() {}\n", "b/b.go", "// Package b is a fixture.\npackage b\n\nfunc G() {}\n"),
	)
	return out
}

func clockSeamScenarios() []gen {
	lib := func(name, category, summary, imports, body string) gen {
		return vl(name, category, "clock-seam", summary, "a.go", "package m\n\nimport (\n\t"+imports+"\n)\n\n"+body)
	}
	return []gen{
		lib("now", Finding, "time.Now in a library package", `"time"`, "func F() time.Time { return time.Now() }\n"),
		lib("since", Finding, "time.Since in a library package", `"time"`, "func F(t time.Time) time.Duration { return time.Since(t) }\n"),
		lib("until", Finding, "time.Until in a library package", `"time"`, "func F(t time.Time) time.Duration { return time.Until(t) }\n"),
		lib("value", Finding, "time.Now as a function value", `"time"`, "var Now = time.Now\n"),
		lib("alias", Finding, "time.Now through an alias", `t "time"`, "func F() t.Time { return t.Now() }\n"),
		lib("dot", Finding, "time.Now through a dot import", `. "time"`, "func F() Time { return Now() }\n"),
		lib("two", Finding, "two reads in one function", `"time"`, "func F() time.Duration { s := time.Now(); return time.Since(s) }\n"),
		lib("sleep", Success, "time.Sleep is not a clock read", `"time"`, "func F() { time.Sleep(1) }\n"),
		lib("unix", Success, "time.Unix is not a clock read", `"time"`, "func F() time.Time { return time.Unix(0, 0) }\n"),
		lib("shadowed", Success, "a local variable named time", `"time"`, "var _ = time.Second\n\ntype clock struct{}\n\nfunc (clock) Now() int { return 0 }\n\nfunc F() int {\n\ttime := clock{}\n\treturn time.Now()\n}\n"),
		lib("local-now", Success, "a local function named Now", `"time"`, "var _ = time.Second\n\nfunc Now() int { return 0 }\n\nfunc F() int { return Now() }\n"),
		vl("app-dir", Success, "clock-seam", "time.Now under app/ is the composition root", "app/a.go", "package app\n\nimport \"time\"\n\nfunc F() time.Time { return time.Now() }\n"),
		vl("cmd-dir", Success, "clock-seam", "time.Now under cmd/", "cmd/x/main.go", "package main\n\nimport \"time\"\n\nfunc main() { _ = time.Now() }\n"),
		vl("main-package", Success, "clock-seam", "time.Now in a main package outside cmd/", "tool/main.go", "package main\n\nimport \"time\"\n\nfunc main() { _ = time.Now() }\n"),
		vl("test-file", Success, "clock-seam", "time.Now in a test file", "a.go", "package m\n", "a_test.go", "package m\n\nimport (\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestX(t *testing.T) { _ = time.Now() }\n"),
		vl("clock-dir", Success, "clock-seam", "time.Now in a folder named clock", "clock/c.go", "package clock\n\nimport \"time\"\n\nfunc Now() time.Time { return time.Now() }\n"),
		vl("clock-prefix", Success, "clock-seam", "time.Now in a folder whose name starts with clock", "clockwork/c.go", "package clockwork\n\nimport \"time\"\n\nfunc Now() time.Time { return time.Now() }\n"),
		vl("clock-suffix", Success, "clock-seam", "time.Now in a folder whose name ends with clock", "fakeclock/c.go", "package fakeclock\n\nimport \"time\"\n\nfunc Now() time.Time { return time.Now() }\n"),
		vl("clock-inside", Finding, "clock-seam", "time.Now in a folder that only contains clock", "myclocks/c.go", "package myclocks\n\nimport \"time\"\n\nfunc Now() time.Time { return time.Now() }\n"),
		vl("nested-app", Finding, "clock-seam", "only a top-level app folder is the composition root", "internal/app/a.go", "package app\n\nimport \"time\"\n\nfunc F() time.Time { return time.Now() }\n"),
		vl("generated", Success, "clock-seam", "time.Now in a generated file", "a.go", "// Code generated by gen. DO NOT EDIT.\n\npackage m\n\nimport \"time\"\n\nfunc F() time.Time { return time.Now() }\n"),
		vl("service-dir", Finding, "clock-seam", "time.Now under service/", "service/s.go", "package service\n\nimport \"time\"\n\nfunc F() time.Time { return time.Now() }\n"),
	}
}

func envRootScenarios() []gen {
	lib := func(name, category, summary, imports, body string) gen {
		return vl(name, category, "env-root", summary, "a.go", "package m\n\nimport (\n\t"+imports+"\n)\n\n"+body)
	}
	return []gen{
		lib("getenv", Finding, "os.Getenv in a library package", `"os"`, "func F() string { return os.Getenv(\"HOME\") }\n"),
		lib("lookupenv", Finding, "os.LookupEnv in a library package", `"os"`, "func F() bool { _, ok := os.LookupEnv(\"HOME\"); return ok }\n"),
		lib("environ", Finding, "os.Environ in a library package", `"os"`, "func F() []string { return os.Environ() }\n"),
		lib("value", Finding, "os.Getenv as a function value", `"os"`, "var Get = os.Getenv\n"),
		lib("alias", Finding, "os.Getenv through an alias", `o "os"`, "func F() string { return o.Getenv(\"X\") }\n"),
		lib("dot", Finding, "os.Getenv through a dot import", `. "os"`, "func F() string { return Getenv(\"X\") }\n"),
		lib("setenv", Success, "os.Setenv is not a read", `"os"`, "func F() error { return os.Setenv(\"X\", \"1\") }\n"),
		lib("expand", Success, "os.ExpandEnv is not in the list", `"os"`, "func F() string { return os.ExpandEnv(\"$X\") }\n"),
		lib("syscall", Success, "syscall.Getenv is another package", `"syscall"`, "func F() string { v, _ := syscall.Getenv(\"X\"); return v }\n"),
		lib("shadowed", Success, "a local variable named os", `"os"`, "var _ = os.Args\n\ntype env struct{}\n\nfunc (env) Getenv(string) string { return \"\" }\n\nfunc F() string {\n\tos := env{}\n\treturn os.Getenv(\"X\")\n}\n"),
		lib("closure", Finding, "os.Getenv in a closure", `"os"`, "var F = func() string { return os.Getenv(\"X\") }\n"),
		vl("app-dir", Success, "env-root", "os.Getenv under app/", "app/a.go", "package app\n\nimport \"os\"\n\nfunc F() string { return os.Getenv(\"X\") }\n"),
		vl("cmd-dir", Success, "env-root", "os.Getenv under cmd/", "cmd/x/main.go", "package main\n\nimport \"os\"\n\nfunc main() { _ = os.Getenv(\"X\") }\n"),
		vl("main-package", Success, "env-root", "os.Getenv in a main package outside cmd/", "tool/main.go", "package main\n\nimport \"os\"\n\nfunc main() { _ = os.Getenv(\"X\") }\n"),
		vl("test-file", Success, "env-root", "os.Getenv in a test file", "a.go", "package m\n", "a_test.go", "package m\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestX(t *testing.T) { _ = os.Getenv(\"X\") }\n"),
		vl("testkit", Finding, "env-root", "a folder named testkit is not a test kit by name alone", "testkit/k.go", "package testkit\n\nimport \"os\"\n\nfunc F() string { return os.Getenv(\"X\") }\n"),
		vl("generated", Success, "env-root", "os.Getenv in a generated file", "a.go", "// Code generated by gen. DO NOT EDIT.\n\npackage m\n\nimport \"os\"\n\nfunc F() string { return os.Getenv(\"X\") }\n"),
		vl("core-dir", Finding, "env-root", "os.Getenv under core/", "core/c.go", "package core\n\nimport \"os\"\n\nfunc F() string { return os.Getenv(\"X\") }\n"),
		vl("nested-cmd", Success, "env-root", "os.Getenv under a nested cmd folder", "tools/cmd/x/main.go", "package main\n\nimport \"os\"\n\nfunc main() { _ = os.Getenv(\"X\") }\n"),
	}
}

func adrRefScenarios() []gen {
	cases := []struct{ name, category, src, summary string }{
		{"comment-id", Finding, "package m\n\n// F follows {A}-0012.\nfunc F() {}\n", "a design-record id in a doc comment"},
		{"string-id", Finding, "package m\n\nconst S = \"see {A}-7\"\n", "a design-record id in a string literal"},
		{"raw-string", Finding, "package m\n\nconst S = `see {A}-7`\n", "a design-record id in a raw string"},
		{"lower-case", Finding, "package m\n\n// F follows {a}-12.\nfunc F() {}\n", "a lower-case design-record id"},
		{"space", Finding, "package m\n\n// F follows {A} 12.\nfunc F() {}\n", "a design-record id with a space"},
		{"folder-path", Finding, "package m\n\nconst P = \"docs/{a}/0001-x.md\"\n", "a record-folder path in a string"},
		{"folder-comment", Success, "package m\n\n// F is described in docs/{a}.\nfunc F() {}\n", "a record folder named at the end of a sentence is not a path"},
		{"address", Success, "package m\n\n// F reads the address.\nfunc F() {}\n", "the word address is not a reference"},
		{"adrenaline", Success, "package m\n\nconst S = \"adrenaline\"\n", "a word that starts with adr"},
		{"no-number", Success, "package m\n\n// F follows the {A}.\nfunc F() {}\n", "the record acronym without a number"},
		{"identifier", Success, "package m\n\nvar {A}7 = 1\n", "an identifier is not a comment or a string"},
		{"inline", Finding, "package m\n\nfunc F() {\n\t_ = 1 // {A}-3\n}\n", "a design-record id in a trailing comment"},
		{"block", Finding, "package m\n\n/* {A}-3 */\nfunc F() {}\n", "a design-record id in a block comment"},
		{"rune", Success, "package m\n\nvar r = 'a'\n\nvar _ = r\n", "a file without adr at all"},
	}
	var out []gen
	for _, c := range cases {
		out = append(out, vl(c.name, c.category, "adr-ref", c.summary, "a.go", records.Replace(c.src)))
	}
	out = append(out,
		vl("test-file", Finding, "adr-ref", "a design-record id in a test file", "a.go", "package m\n", "a_test.go", records.Replace("package m\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) { t.Log(\"{A}-4\") }\n")),
		vl("generated", Success, "adr-ref", "a design-record id in a generated file", "a.go", records.Replace("// Code generated by gen. DO NOT EDIT.\n\npackage m\n\nconst S = \"{A}-4\"\n")),
	)
	return out
}

func layoutScenarios() []gen {
	folder := func(name, category, dir, summary string) gen {
		return vl(name, category, "layout", summary, "a.go", "package m\n", dir+"/x.go", "package "+last(dir)+"\n\n// X is a symbol.\nconst X = 1\n")
	}
	imp := func(name, category, from, to, summary string) gen {
		return vl(name, category, "layout", summary, "a.go", "package m\n",
			to+"/x.go", "package "+last(to)+"\n\n// X is a symbol.\nconst X = 1\n",
			from+"/y.go", "package "+last(from)+"\n\nimport \"example.com/m/"+to+"\"\n\n// Y is a symbol.\nconst Y = "+last(to)+".X\n")
	}
	out := []gen{
		folder("domain", Finding, "domain", "a domain folder"),
		folder("pkg", Finding, "pkg", "a pkg folder"),
		folder("utils", Finding, "utils", "a utils folder"),
		folder("nested-common", Finding, "internal/common", "a common folder under internal"),
		folder("adapters", Finding, "adapters", "an adapters folder"),
		folder("infra", Finding, "infra", "an infra folder"),
		folder("core", Success, "core", "a core folder"),
		folder("port", Success, "port", "a port folder"),
		folder("service", Success, "service", "a service folder"),
		folder("feature", Success, "billing", "a folder named after a feature"),
		folder("libs", Success, "libs", "a folder that only resembles lib"),
		imp("core-to-service", Finding, "core", "service", "core imports service, against the layers"),
		imp("port-to-core", Finding, "port", "core", "port imports core, against the layers"),
		imp("core-to-port", Success, "core", "port", "core imports port"),
		imp("service-to-core", Success, "service", "core", "service imports core"),
		imp("app-to-service", Success, "app", "service", "app imports service"),
		imp("core-to-app", Finding, "core", "app", "core imports app"),
		imp("schema-to-core", Finding, "schema", "core", "schema imports core"),
		imp("api-to-schema", Success, "api", "schema", "api imports schema"),
	}
	return out
}
