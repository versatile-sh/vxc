package conformance

import (
	"io/fs"
	"os"
	"slices"
	"strings"
)

const unqueryvetBuilders = "../../lint/typed/native/testdata/extra/unqueryvet/go1.24"

var unqueryvetBuilderPackages = []string{"bbun", "bent", "bgorm", "bjet", "bpgx", "bsqlboiler", "bsqlx", "bsquirrel"}

func unqueryvetBuilderFiles() []string {
	root := os.DirFS(unqueryvetBuilders)
	var paths []string
	err := fs.WalkDir(root, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if top, _, _ := strings.Cut(p, "/"); top == "_stub" || slices.Contains(unqueryvetBuilderPackages, top) {
			paths = append(paths, p)
		}
		return nil
	})
	if err != nil {
		panic(err)
	}
	slices.Sort(paths)
	extra, err := fs.ReadFile(root, "go.mod.extra")
	if err != nil {
		panic(err)
	}
	files := []string{"go.mod", gomod("example.com/m") + "\n" + string(extra)}
	for _, p := range paths {
		b, err := fs.ReadFile(root, p)
		if err != nil {
			panic(err)
		}
		files = append(files, p, string(b))
	}
	return files
}

func unqueryvetScenario(name, category, enable, settings, summary string) gen {
	cfg := "version: \"2\"\nlinters:\n  default: none\n  enable: [" + enable + "]\n" + settings
	return gen{name: "unqueryvet/" + name, tool: "vxlint", peers: "golangci-lint", category: category, tags: "unqueryvet setting read-through", summary: summary,
		files: append([]string{".golangci.yml", cfg}, unqueryvetBuilderFiles()...)}
}

func unqueryvetScenarios() []gen {
	return []gen{
		unqueryvetScenario("sql-builders-syntax", Finding, "unqueryvet", "", "unqueryvet alone loads no types in golangci-lint, so no SQL builder check fires"),
		unqueryvetScenario("sql-builders-typed", Finding, "unqueryvet, errcheck", "", "errcheck gives unqueryvet type information, so every SQL builder check fires"),
		unqueryvetScenario("sql-builders-off", Finding, "unqueryvet, errcheck", "  settings:\n    unqueryvet:\n      check-sql-builders: false\n", "check-sql-builders: false turns the SQL builder checks off"),
		unqueryvetScenario("sql-builders-some", Finding, "unqueryvet, errcheck", "  settings:\n    unqueryvet:\n      sql-builders:\n        squirrel: false\n        jet: false\n", "a builder set to false stops its check alone"),
	}
}
