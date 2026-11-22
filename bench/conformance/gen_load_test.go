package conformance

import "strings"

func ld(name, category, tags, summary string, files ...string) gen {
	return gen{name: name, tool: "kit/load", peers: "go-list", category: category, tags: "load " + tags, summary: summary, files: files}
}

func mod(files ...string) []string {
	return append([]string{"go.mod", gomod("example.com/m")}, files...)
}

func goFile(pkg string, imports ...string) string {
	src := "package " + pkg + "\n"
	if len(imports) > 0 {
		src += "\nimport (\n"
		for _, i := range imports {
			src += "\t_ \"" + i + "\"\n"
		}
		src += ")\n"
	}
	return src
}

func requireReplace(path, dir string) string {
	return "\nrequire " + path + " v0.0.0\n\nreplace " + path + " => " + dir + "\n"
}

func loadScenarios() []gen {
	out := []gen{
		ld("layout/single", Success, "layout", "one package", mod("a.go", goFile("m", "strings"))...),
		ld("layout/no-imports", Success, "layout", "one package that imports nothing", mod("a.go", goFile("m"))...),
		ld("layout/internal-test", Success, "layout test", "a package with an internal test", mod("a.go", goFile("m"), "a_test.go", goFile("m", "testing"))...),
		ld("layout/external-test", Success, "layout test", "a package with an external test", mod("a.go", goFile("m"), "a_test.go", goFile("m_test", "testing", "example.com/m"))...),
		ld("layout/both-tests", Success, "layout test", "a package with internal and external tests", mod("a.go", goFile("m"), "a_test.go", goFile("m", "testing"), "b_test.go", goFile("m_test", "testing", "example.com/m"))...),
		ld("layout/test-only-import", Success, "layout test", "an import used only by the test", mod("a.go", goFile("m", "strings"), "a_test.go", goFile("m", "testing/quick"))...),
		ld("layout/xtest-other-package", Success, "layout test", "an external test that imports a sibling package", mod("a.go", goFile("m"), "b/b.go", goFile("b"), "a_test.go", goFile("m_test", "example.com/m", "example.com/m/b"))...),
		ld("layout/test-recompiles-dependency", Success, "layout test", "a test of b makes a, which imports b, recompile for b's test", mod("a/a.go", goFile("a", "example.com/m/b"), "b/b.go", goFile("b"), "b/b_test.go", goFile("b_test", "example.com/m/a", "example.com/m/b"))...),
		ld("layout/only-tests", Success, "layout test", "a folder with test files only", mod("a.go", goFile("m"), "t/t_test.go", goFile("t", "testing"))...),
		ld("layout/only-xtest", Success, "layout test", "a folder with an external test file only", mod("a.go", goFile("m"), "t/t_test.go", goFile("t_test", "testing"))...),
		ld("layout/chain", Success, "layout", "a imports b imports c", mod("a/a.go", goFile("a", "example.com/m/b"), "b/b.go", goFile("b", "example.com/m/c"), "c/c.go", goFile("c", "fmt"))...),
		ld("layout/diamond", Success, "layout", "a diamond of imports", mod("a/a.go", goFile("a", "example.com/m/b", "example.com/m/c"), "b/b.go", goFile("b", "example.com/m/d"), "c/c.go", goFile("c", "example.com/m/d"), "d/d.go", goFile("d"))...),
		ld("layout/internal-allowed", Success, "layout internal", "an internal package used by its parent's subtree", mod("a.go", goFile("m", "example.com/m/internal/x"), "internal/x/x.go", goFile("x"))...),
		ld("layout/internal-deep", Success, "layout internal", "a nested internal package used from its parent", mod("a/a.go", goFile("a", "example.com/m/a/internal/x"), "a/internal/x/x.go", goFile("x"))...),
		ld("layout/internal-forbidden", Finding, "layout internal error", "an internal package imported from outside its parent", mod("a/a.go", goFile("a", "example.com/m/b/internal/x"), "b/internal/x/x.go", goFile("x"))...),
		ld("layout/main-package", Success, "layout", "a main package under cmd/", mod("cmd/x/main.go", "package main\n\nfunc main() {}\n")...),
		ld("layout/main-with-test", Success, "layout test", "a main package with a test", mod("cmd/x/main.go", "package main\n\nfunc main() {}\n", "cmd/x/main_test.go", goFile("main", "testing"))...),
		ld("layout/import-main", Finding, "layout error", "importing a main package is an error", mod("a.go", goFile("m", "example.com/m/cmd/x"), "cmd/x/main.go", "package main\n\nfunc main() {}\n")...),
		ld("layout/testdata", Success, "layout", "testdata is not matched by ./...", mod("a.go", goFile("m"), "testdata/x/x.go", goFile("x"))...),
		ld("layout/underscore", Success, "layout", "a folder starting with _ is not matched", mod("a.go", goFile("m"), "_x/x.go", goFile("x"))...),
		ld("layout/dot-dir", Success, "layout", "a folder starting with . is not matched", mod("a.go", goFile("m"), ".x/x.go", goFile("x"))...),
		ld("layout/ignored-file-names", Success, "layout", "files starting with _ or . are ignored", mod("a.go", goFile("m"), "_b.go", "package other\n", ".c.go", "package other\n")...),
		ld("layout/nested-module", Success, "layout modules", "a nested module is not part of ./...", mod("a.go", goFile("m"), "sub/go.mod", gomod("example.com/sub"), "sub/x.go", goFile("x"))...),
		ld("layout/empty-parent", Success, "layout", "a folder without Go files whose child has some", mod("a.go", goFile("m"), "x/y/y.go", goFile("y"))...),
		ld("layout/doc-only", Success, "layout", "a package with only a doc file", mod("doc.go", "// Package m is documented.\npackage m\n")...),
		ld("layout/vendor-folder-not-matched", Success, "layout vendor", "./... does not walk into vendor/", mod("a.go", goFile("m"), "vendor/example.com/v/v.go", goFile("v"), "vendor/modules.txt", "")...),
		ld("layout/generics", Success, "layout", "a generic package and its user", mod("a/a.go", "package a\n\nfunc Map[T, U any](s []T, f func(T) U) []U { return nil }\n", "b/b.go", "package b\n\nimport \"example.com/m/a\"\n\nvar _ = a.Map[int, int]\n")...),
		ld("layout/std-heavy", Success, "layout std", "a package that pulls in net/http", mod("a.go", goFile("m", "net/http", "encoding/json"))...),
		ld("layout/unsafe", Success, "layout std", "a package that imports unsafe", mod("a.go", goFile("m", "unsafe"))...),
		ld("layout/runtime-cgo-free", Success, "layout std", "a package that imports os/user", mod("a.go", goFile("m", "os/user"))...),
	}
	out = append(out, goListShapes()...)
	out = append(out, errorScenarios()...)
	out = append(out, moduleScenarios()...)
	out = append(out, buildScenarios()...)
	out = append(out, embedScenarios()...)
	out = append(out, patternScenarios()...)
	return out
}

func errorScenarios() []gen {
	return []gen{
		ld("error/unknown-module", Finding, "error modules", "an import that no required module provides", mod("a.go", goFile("m", "github.com/none/x"))...),
		ld("error/unknown-std", Finding, "error", "an import of a standard-looking package that does not exist", mod("a.go", goFile("m", "notapkg"))...),
		ld("error/unknown-std-nested", Finding, "error", "an import of a missing package under an existing std path", mod("a.go", goFile("m", "encoding/nothere"))...),
		ld("error/missing-local", Finding, "error", "an import of a missing package of the main module", mod("a.go", goFile("m", "example.com/m/nothere"))...),
		ld("error/cycle", Finding, "error", "an import cycle", mod("a/a.go", goFile("a", "example.com/m/b"), "b/b.go", goFile("b", "example.com/m/a"))...),
		ld("error/self-import", Finding, "error", "a package that imports itself", mod("a/a.go", goFile("a", "example.com/m/a"))...),
		ld("error/test-cycle", Finding, "error test", "an internal test that imports a package importing the package under test", mod("a/a.go", goFile("a"), "a/a_test.go", goFile("a", "example.com/m/b"), "b/b.go", goFile("b", "example.com/m/a"))...),
		ld("error/package-clause", Finding, "error syntax", "a file without a valid package clause", mod("a.go", "pkg m\n")...),
		ld("error/import-syntax", Finding, "error syntax", "an import block that does not parse", mod("a.go", "package m\n\nimport (\n\t\"fmt\"\n")...),
		ld("error/body-syntax", Success, "syntax", "a syntax error in a body is not a load error", mod("a.go", "package m\n\nfunc F() { x := }\n")...),
		ld("error/mixed-packages", Finding, "error", "two package names in one folder", mod("a.go", goFile("a"), "b.go", goFile("b"))...),
		ld("error/test-package-name", Finding, "error test", "a test file with a third package name", mod("a.go", goFile("m"), "a_test.go", goFile("other"))...),
		ld("error/relative-import", Finding, "error", "a relative import path", mod("a.go", goFile("m", "./b"), "b/b.go", goFile("b"))...),
		ld("error/invalid-import-path", Finding, "error", "an import path with a space", mod("a.go", goFile("m", "bad path"))...),
		ld("error/dependency-error", Finding, "error", "a package whose dependency has an error", mod("a/a.go", goFile("a", "example.com/m/b"), "b/b.go", goFile("b", "github.com/none/x"))...),
		expect(ld("error/bad-go-mod", Failure, "error modules", "a go.mod that does not parse", "go.mod", "module example.com/m\n\ngo 1.24\n\nrequire (\n", "a.go", goFile("m")), "syntax error (unterminated block", "syntax error (unterminated block"),
		expect(ld("error/go-mod-unknown-directive", Failure, "error modules", "a go.mod with an unknown directive", "go.mod", gomod("example.com/m")+"\nfrobnicate x\n", "a.go", goFile("m")), "unknown directive: frobnicate", "unknown directive: frobnicate"),
		expect(ld("error/too-new-go", Failure, "error modules", "a go.mod that asks for a newer Go than the local toolchain", "go.mod", "module example.com/m\n\ngo 1.99\n", "a.go", goFile("m")), "go.mod requires go >= 1.99", "go.mod requires go >= 1.99"),
		ld("error/replace-not-required", Finding, "error modules", "a replaced module that go.mod does not require", "go.mod", gomod("example.com/m")+"\nreplace example.com/dep => ./dep\n", "a.go", goFile("m", "example.com/dep"), "dep/go.mod", gomod("example.com/dep"), "dep/d.go", goFile("dep")),
		ld("error/required-not-in-cache", Finding, "error modules", "a required module that is neither replaced nor in the module cache", "go.mod", gomod("example.com/m")+"\nrequire example.com/absent v1.2.3\n", "a.go", goFile("m", "example.com/absent")),
		ld("error/replace-dir-missing", Finding, "error modules", "a replacement folder that does not exist", "go.mod", gomod("example.com/m")+requireReplace("example.com/dep", "./nothere"), "a.go", goFile("m", "example.com/dep")),
		ld("error/excluded-by-tags", Finding, "error build-tags", "a folder whose every file is excluded by build constraints", mod("a.go", goFile("m", "example.com/m/b"), "b/b.go", "//go:build ignore\n\npackage b\n")...),
		ld("error/empty-file", Finding, "error syntax", "an empty Go file", mod("a.go", "")...),
	}
}

func moduleScenarios() []gen {
	dep := func(path string) []string {
		return []string{"dep/go.mod", gomod(path), "dep/d.go", goFile(last(path), "strings"), "dep/sub/s.go", goFile("sub")}
	}
	work := func(body string, files ...string) []string {
		return append([]string{"go.work", "go 1.24\n\n" + body}, files...)
	}
	return []gen{
		ld("modules/replace-dir", Success, "modules replace", "a required module replaced by a folder", append([]string{"go.mod", gomod("example.com/m") + requireReplace("example.com/dep", "./dep"), "a.go", goFile("m", "example.com/dep")}, dep("example.com/dep")...)...),
		ld("modules/replace-subpackage", Success, "modules replace", "a subpackage of a replaced module", append([]string{"go.mod", gomod("example.com/m") + requireReplace("example.com/dep", "./dep"), "a.go", goFile("m", "example.com/dep/sub")}, dep("example.com/dep")...)...),
		ld("modules/replace-versioned", Success, "modules replace", "a replace that names the required version", append([]string{"go.mod", gomod("example.com/m") + "\nrequire example.com/dep v1.0.0\n\nreplace example.com/dep v1.0.0 => ./dep\n", "a.go", goFile("m", "example.com/dep")}, dep("example.com/dep")...)...),
		ld("modules/replace-major", Success, "modules replace", "a /v2 module path replaced by a folder", append([]string{"go.mod", gomod("example.com/m") + "\nrequire example.com/dep/v2 v2.0.0\n\nreplace example.com/dep/v2 => ./dep\n", "a.go", goFile("m", "example.com/dep/v2")}, dep("example.com/dep/v2")...)...),
		ld("modules/replace-with-tests", Success, "modules replace test", "a replaced module's tests are not loaded", append([]string{"go.mod", gomod("example.com/m") + requireReplace("example.com/dep", "./dep"), "a.go", goFile("m", "example.com/dep"), "dep/d_test.go", goFile("dep", "testing")}, dep("example.com/dep")...)...),
		ld("modules/replace-missing-package", Finding, "modules replace error", "a package the replaced module does not have", append([]string{"go.mod", gomod("example.com/m") + requireReplace("example.com/dep", "./dep"), "a.go", goFile("m", "example.com/dep/nothere")}, dep("example.com/dep")...)...),
		ld("modules/replace-chain", Success, "modules replace", "two replaced modules where one imports the other", "go.mod", gomod("example.com/m")+"\nrequire (\n\texample.com/x v0.0.0\n\texample.com/y v0.0.0\n)\n\nreplace (\n\texample.com/x => ./x\n\texample.com/y => ./y\n)\n",
			"a.go", goFile("m", "example.com/x"), "x/go.mod", gomod("example.com/x")+"\nrequire example.com/y v0.0.0\n", "x/x.go", goFile("x", "example.com/y"), "y/go.mod", gomod("example.com/y"), "y/y.go", goFile("y")),
		ld("modules/go-mod-toolchain", Success, "modules", "a go.mod with a toolchain line", "go.mod", "module example.com/m\n\ngo 1.24\n\ntoolchain go1.27.3\n", "a.go", goFile("m")),
		ld("modules/go-mod-old-go", Success, "modules", "a go.mod with go 1.16", "go.mod", "module example.com/m\n\ngo 1.16\n", "a.go", goFile("m")),
		ld("modules/go-mod-no-go-line", Success, "modules", "a go.mod without a go line", "go.mod", "module example.com/m\n", "a.go", goFile("m")),
		ld("modules/go-mod-retract", Success, "modules", "a go.mod with retract and exclude", "go.mod", gomod("example.com/m")+"\nretract v1.0.0\n\nexclude example.com/x v1.0.0\n", "a.go", goFile("m")),
		ld("modules/short-module-path", Success, "modules", "a module path without a dot", "go.mod", gomod("m"), "a.go", goFile("m"), "b/b.go", goFile("b", "m")),
		withArgs(ld("modules/workspace", Success, "modules workspace", "a workspace of two modules", work("use (\n\t./a\n\t./b\n)\n", "a/go.mod", gomod("example.com/a"), "a/a.go", goFile("a", "example.com/b"), "b/go.mod", gomod("example.com/b"), "b/b.go", goFile("b"))...), "./a/... ./b/..."),
		ld("modules/workspace-root-module", Success, "modules workspace", "a workspace that uses the root module and a child", work("use (\n\t.\n\t./sub\n)\n", "go.mod", gomod("example.com/m"), "a.go", goFile("m", "example.com/sub"), "sub/go.mod", gomod("example.com/sub"), "sub/s.go", goFile("sub"))...),
		withArgs(ld("modules/workspace-tests", Success, "modules workspace test", "a workspace module with tests", work("use ./a\n", "a/go.mod", gomod("example.com/a"), "a/a.go", goFile("a"), "a/a_test.go", goFile("a_test", "testing", "example.com/a"))...), "./a/..."),
		withArgs(ld("modules/workspace-replace", Success, "modules workspace replace", "a replace in go.work", work("use ./a\n\nreplace example.com/dep => ./dep\n", "a/go.mod", gomod("example.com/a")+"\nrequire example.com/dep v0.0.0\n", "a/a.go", goFile("a", "example.com/dep"), "dep/go.mod", gomod("example.com/dep"), "dep/d.go", goFile("dep"))...), "./a/..."),
		withEnv(ld("modules/workspace-off", Success, "modules workspace", "GOWORK=off ignores go.work", work("use ./nothere\n", "go.mod", gomod("example.com/m"), "a.go", goFile("m"))...), "GOWORK=off"),
		expect(ld("modules/workspace-bad-syntax", Failure, "modules workspace error", "a go.work that does not parse", "go.work", "go 1.24\n\nuse (\n", "go.mod", gomod("example.com/m"), "a.go", goFile("m")), "syntax error (unterminated block", "syntax error (unterminated block"),
		ld("modules/vendor", Success, "modules vendor", "a vendored dependency", "go.mod", gomod("example.com/m")+"\nrequire example.com/dep v1.0.0\n", "a.go", goFile("m", "example.com/dep"),
			"vendor/modules.txt", "# example.com/dep v1.0.0\n## explicit\nexample.com/dep\n", "vendor/example.com/dep/d.go", goFile("dep")),
		ld("modules/vendor-subpackage", Success, "modules vendor", "a vendored subpackage", "go.mod", gomod("example.com/m")+"\nrequire example.com/dep v1.0.0\n", "a.go", goFile("m", "example.com/dep/sub"),
			"vendor/modules.txt", "# example.com/dep v1.0.0\n## explicit\nexample.com/dep/sub\n", "vendor/example.com/dep/sub/s.go", goFile("sub")),
		ld("modules/vendor-missing-package", Finding, "modules vendor error", "an import the vendor folder does not hold", "go.mod", gomod("example.com/m")+"\nrequire example.com/dep v1.0.0\n", "a.go", goFile("m", "example.com/dep/other"),
			"vendor/modules.txt", "# example.com/dep v1.0.0\n## explicit\nexample.com/dep\n", "vendor/example.com/dep/d.go", goFile("dep")),
		withEnv(ld("modules/vendor-mod-mod", Success, "modules vendor", "-mod=mod ignores vendor/ and uses the replacement", "go.mod", gomod("example.com/m")+requireReplace("example.com/dep", "./dep"), "a.go", goFile("m", "example.com/dep"),
			"dep/go.mod", gomod("example.com/dep"), "dep/d.go", goFile("dep"), "vendor/modules.txt", "# example.com/dep v0.0.0 => ./dep\n## explicit\nexample.com/dep\n# example.com/dep => ./dep\n", "vendor/example.com/dep/d.go", goFile("dep")), "GOFLAGS=-mod=mod"),
	}
}

func buildScenarios() []gen {
	tagged := func(tag string) []string {
		return mod("a.go", goFile("m"), "b.go", "//go:build "+tag+"\n\npackage m\n\nimport _ \"strings\"\n", "c_test.go", "//go:build "+tag+"\n\npackage m\n\nimport _ \"testing\"\n")
	}
	suffixes := mod("a.go", goFile("m"), "a_linux.go", goFile("m", "syscall"), "a_windows.go", goFile("m", "unicode/utf16"), "a_darwin.go", goFile("m"), "a_amd64.go", goFile("m"), "a_arm64.go", goFile("m"), "a_windows_arm64.go", goFile("m"), "a_linux_test.go", goFile("m", "testing"))
	var out []gen
	for _, env := range []string{"", "GOOS=windows", "GOOS=darwin", "GOARCH=arm64", "GOOS=windows GOARCH=arm64", "GOOS=freebsd GOARCH=386", "GOOS=js GOARCH=wasm", "GOOS=wasip1 GOARCH=wasm"} {
		name := "default"
		if env != "" {
			name = strings.ToLower(strings.NewReplacer("GOOS=", "", "GOARCH=", "", " ", "-").Replace(env))
		}
		out = append(out, withEnv(ld("build/suffixes-"+name, Success, "build-tags goos", "file name suffixes under "+name, suffixes...), env))
	}
	for _, c := range []struct{ name, tag, env, summary string }{
		{"tag-unset", "integration", "", "a custom tag that is not set"},
		{"tag-set", "integration", "GOFLAGS=-tags=integration", "a custom tag set through GOFLAGS"},
		{"tag-two", "a && b", "GOFLAGS=-tags=a,b", "two tags set through GOFLAGS"},
		{"tag-negated", "!integration", "GOFLAGS=-tags=integration", "a negated tag that is set"},
		{"tag-or", "linux || windows", "GOOS=windows", "an or expression under GOOS=windows"},
		{"tag-ignore", "ignore", "", "the ignore tag"},
		{"tag-cgo", "cgo", "", "the cgo tag with cgo on"},
		{"tag-cgo-off", "cgo", "CGO_ENABLED=0", "the cgo tag with cgo off"},
		{"tag-go-version", "go1.21", "", "a release tag that holds"},
		{"tag-future-go", "go1.99", "", "a release tag of a future Go"},
		{"tag-unix", "unix", "", "the unix tag on linux"},
		{"tag-unix-windows", "unix", "GOOS=windows", "the unix tag under GOOS=windows"},
		{"tag-gc", "gc", "", "the compiler tag"},
	} {
		out = append(out, withEnv(ld("build/"+c.name, Success, "build-tags", c.summary, tagged(c.tag)...), c.env))
	}
	out = append(out,
		ld("build/plus-build", Success, "build-tags", "a legacy // +build line", mod("a.go", goFile("m"), "b.go", "// +build ignore\n\npackage m\n")...),
		ld("build/cgo", Success, "cgo", "a cgo file", mod("a.go", goFile("m"), "c.go", "package m\n\n// #include <stdlib.h>\nimport \"C\"\n\n// F frees.\nfunc F() { C.free(nil) }\n")...),
		withEnv(ld("build/cgo-off", Success, "cgo", "a cgo file with cgo off", mod("a.go", goFile("m"), "c.go", "package m\n\nimport \"C\"\n")...), "CGO_ENABLED=0"),
		ld("build/cgo-test", Success, "cgo test", "a cgo package with a test", mod("c.go", "package m\n\nimport \"C\"\n", "c_test.go", goFile("m", "testing"))...),
		withEnv(ld("build/cgo-only-off", Finding, "cgo error", "a package of cgo files only, with cgo off", mod("a.go", goFile("m", "example.com/m/c"), "c/c.go", "package c\n\nimport \"C\"\n")...), "CGO_ENABLED=0"),
		ld("build/cgo-imports-std", Success, "cgo", "a cgo file that also imports a standard package", mod("c.go", "package m\n\nimport \"C\"\n\nimport _ \"unsafe\"\n")...),
		ld("build/test-tag-only", Success, "build-tags test", "a test file excluded by a tag", mod("a.go", goFile("m"), "a_test.go", "//go:build integration\n\npackage m\n")...),
		ld("build/bad-constraint", Finding, "build-tags error", "a malformed build constraint", mod("a.go", goFile("m"), "b.go", "//go:build (linux\n\npackage m\n")...),
	)
	return out
}

func embedScenarios() []gen {
	file := func(directive string, extra ...string) []string {
		return mod(append([]string{"a.go", "package m\n\nimport _ \"embed\"\n\n" + directive + "\nvar s string\n\nvar _ = s\n"}, extra...)...)
	}
	fs := func(directive string, extra ...string) []string {
		return mod(append([]string{"a.go", "package m\n\nimport \"embed\"\n\n" + directive + "\nvar f embed.FS\n\nvar _ = f\n"}, extra...)...)
	}
	return []gen{
		ld("embed/file", Success, "embed", "one embedded file", file("//go:embed x.txt", "x.txt", "x\n")...),
		ld("embed/glob", Success, "embed", "a glob of files", fs("//go:embed *.txt", "x.txt", "x\n", "y.txt", "y\n", "z.md", "z\n")...),
		ld("embed/dir", Success, "embed", "a folder", fs("//go:embed static", "static/a.txt", "a\n", "static/b/c.txt", "c\n")...),
		ld("embed/dir-hidden", Success, "embed", "a folder whose hidden and underscore files are left out", fs("//go:embed static", "static/a.txt", "a\n", "static/.h", "h\n", "static/_u", "u\n")...),
		ld("embed/all-prefix", Success, "embed", "all: keeps hidden files", fs("//go:embed all:static", "static/a.txt", "a\n", "static/.h", "h\n")...),
		ld("embed/two-patterns", Success, "embed", "two patterns in one directive", fs("//go:embed x.txt y.txt", "x.txt", "x\n", "y.txt", "y\n")...),
		ld("embed/two-directives", Success, "embed", "two directives on one variable", fs("//go:embed x.txt\n//go:embed y.txt", "x.txt", "x\n", "y.txt", "y\n")...),
		ld("embed/quoted", Success, "embed", "a quoted pattern with a space", file("//go:embed \"a b.txt\"", "a b.txt", "x\n")...),
		ld("embed/missing", Finding, "embed error", "a pattern that matches nothing", file("//go:embed nothere.txt")...),
		ld("embed/parent", Finding, "embed error", "a pattern that leaves the package folder", file("//go:embed ../x.txt", "x.txt", "x\n")...),
		ld("embed/test-file", Success, "embed test", "an embed in a test file", mod("a.go", goFile("m"), "a_test.go", "package m\n\nimport _ \"embed\"\n\n//go:embed x.txt\nvar s string\n\nvar _ = s\n", "x.txt", "x\n")...),
		ld("embed/module-boundary", Finding, "embed error", "a folder that holds another module", fs("//go:embed sub", "sub/go.mod", gomod("example.com/sub"), "sub/a.txt", "a\n")...),
		ld("embed/sorted", Success, "embed", "embedded files from several folders, sorted", fs("//go:embed b a", "a/z.txt", "z\n", "a/a.txt", "a\n", "b/m.txt", "m\n")...),
	}
}

func patternScenarios() []gen {
	tree := mod("a.go", goFile("m", "example.com/m/b"), "b/b.go", goFile("b"), "b/c/c.go", goFile("c"), "d/d.go", goFile("d", "fmt"), "d/d_test.go", goFile("d", "testing"))
	pat := func(name, category, args, summary string) gen {
		g := ld("patterns/"+name, category, "patterns", summary, tree...)
		g.args = args
		return g
	}
	return []gen{
		pat("dot", Success, ".", "the current folder only"),
		pat("subdir", Success, "./b", "one folder"),
		pat("subtree", Success, "./b/...", "one subtree"),
		pat("two-dirs", Success, "./b ./d", "two folders"),
		pat("import-path", Success, "example.com/m/d", "an import path of the main module"),
		pat("module-wildcard", Success, "example.com/m/...", "the module path with /..."),
		pat("std-package", Success, "strings", "a standard package"),
		pat("std-and-local", Success, "fmt ./d", "a standard package and a folder"),
		pat("missing-import-path", Finding, "example.com/m/nothere", "an import path that does not exist"),
		pat("overlap", Success, "./... ./b", "overlapping patterns"),
	}
}

func expect(g gen, self, peer string) gen {
	g.expect = []string{g.tool + ": " + self, g.peers + ": " + peer}
	return g
}

func withArgs(g gen, args string) gen {
	g.args = args
	return g
}

func goListShapes() []gen {
	work := func(body string, files ...string) []string {
		return append([]string{"go.work", "go 1.24\n\n" + body}, files...)
	}
	return []gen{
		ld("shape/missing-go-mod", Finding, "error modules", "a folder without go.mod: the pattern carries the error", "a.go", goFile("m")),
		expect(ld("shape/vendor-inconsistent", Failure, "modules vendor error", "a vendor/modules.txt that does not match go.mod", "go.mod", gomod("example.com/m")+"\nrequire example.com/dep v1.0.0\n", "a.go", goFile("m", "example.com/dep"),
			"vendor/modules.txt", "# example.com/dep v0.9.0\n## explicit\nexample.com/dep\n", "vendor/example.com/dep/d.go", goFile("dep")), "inconsistent vendoring", "inconsistent vendoring"),
		expect(ld("shape/vendor-old-go", Failure, "modules vendor error", "below go 1.14 vendor/ is not used and the unpruned graph needs go.sum", "go.mod", "module example.com/m\n\ngo 1.13\n\nrequire example.com/dep v1.0.0\n", "a.go", goFile("m", "example.com/dep"),
			"vendor/modules.txt", "# example.com/dep v1.0.0\nexample.com/dep\n", "vendor/example.com/dep/d.go", goFile("dep")), "missing go.sum entry for go.mod file", "missing go.sum entry for go.mod file"),
		ld("shape/workspace-root", Finding, "modules workspace error", "./... at the root of a workspace that is not a module", work("use (\n\t./a\n\t./b\n)\n", "a/go.mod", gomod("example.com/a"), "a/a.go", goFile("a"), "b/go.mod", gomod("example.com/b"), "b/b.go", goFile("b"))...),
		withArgs(ld("shape/missing-dir", Finding, "patterns error", "a pattern naming a missing folder", mod("a.go", goFile("m"))...), "./nothere"),
		withArgs(ld("shape/missing-go-mod-std", Success, "modules std", "a standard package outside any module", "a.go", goFile("m")), "strings"),
		expect(ld("shape/workspace-missing-use", Failure, "modules workspace error", "a go.work entry whose folder is missing", work("use ./nothere\n", "a.go", goFile("m"))...), "cannot load module nothere listed in go.work file", "cannot load module nothere listed in go.work file"),
	}
}
