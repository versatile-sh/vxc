package conformance

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/versatile-sh/vxc/lint/migrate"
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

const unqueryvetSameLine = `package same

import sq "github.com/Masterminds/squirrel"

func consume(b sq.SelectBuilder, q string) {}

func G() {
	_ = sq.Select("*").From("SELECT * FROM users")
	consume(sq.Select("*"), "SELECT * FROM users")
	_, _ = sq.Select("*"), "SELECT * FROM users"
	_, _ = "SELECT * FROM users", sq.Select("*")
}
`

func unqueryvetConfig(enable, linters, rest string) string {
	return "version: \"2\"\nlinters:\n  default: none\n  enable: [" + enable + "]\n" + linters + rest
}

func unqueryvetScenario(name, tags, cfg, summary string, extra ...string) gen {
	return gen{name: "unqueryvet/" + name, tool: "vxlint", peers: "golangci-lint", category: Finding, tags: "unqueryvet " + tags, summary: summary,
		files: slices.Concat([]string{".golangci.yml", cfg}, extra, unqueryvetBuilderFiles())}
}

func migrated(golangci string) string {
	dir, err := os.MkdirTemp("", "vxc-unqueryvet-migrate-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	if err := os.WriteFile(filepath.Join(dir, ".golangci.yml"), []byte(golangci), 0o600); err != nil {
		panic(err)
	}
	res, _, err := migrate.Golangci(dir, dir)
	if err != nil {
		panic(err)
	}
	return res.Config
}

func unqueryvetScenarios() []gen {
	const readThrough = "setting read-through"
	typed := unqueryvetConfig("unqueryvet, errcheck", "", "")
	alone := unqueryvetConfig("unqueryvet", "", "")
	same := []string{"same/a.go", unqueryvetSameLine}
	noCap := "issues:\n  max-same-issues: 0\n"
	typedNoCap, aloneNoCap := unqueryvetConfig("unqueryvet, errcheck", "", noCap), unqueryvetConfig("unqueryvet", "", noCap)
	return []gen{
		unqueryvetScenario("sql-builders-syntax", readThrough, alone, "unqueryvet alone loads no types in golangci-lint, so no SQL builder check fires"),
		unqueryvetScenario("sql-builders-typed", readThrough, typed, "errcheck gives unqueryvet type information, so every SQL builder check fires"),
		unqueryvetScenario("sql-builders-off", readThrough, unqueryvetConfig("unqueryvet, errcheck", "  settings:\n    unqueryvet:\n      check-sql-builders: false\n", ""), "check-sql-builders: false turns the SQL builder checks off"),
		unqueryvetScenario("sql-builders-some", readThrough, unqueryvetConfig("unqueryvet, errcheck", "  settings:\n    unqueryvet:\n      sql-builders:\n        squirrel: false\n        jet: false\n", ""), "a builder set to false stops its check alone"),
		unqueryvetScenario("sql-builders-fast-only", readThrough, unqueryvetConfig("unqueryvet, errcheck", "  fast-only: true\n", noCap), "fast-only drops errcheck before golangci-lint combines the linters, so unqueryvet gets no types and no SQL builder check fires", same...),
		unqueryvetScenario("sql-builders-nonamedreturns", readThrough, unqueryvetConfig("unqueryvet, nonamedreturns", "", ""), "nonamedreturns loads types in golangci-lint, so the SQL builder checks fire next to vxlint's named-result rule"),
		unqueryvetScenario("sql-builders-written-key", readThrough, unqueryvetConfig("unqueryvet, errcheck", "  settings:\n    unqueryvet:\n      vxc-types-info: false\n", ""), "golangci-lint ignores a written vxc-types-info, so the SQL builder checks still fire next to errcheck"),
		unqueryvetScenario("sql-builders-same-line", readThrough, unqueryvetConfig("unqueryvet, errcheck", "", "issues:\n  max-same-issues: 0\n"), "uniq-by-line keeps the unqueryvet finding emitted first on a line: the SQL string before the builder, the builder chain before its own Select", same...),
		unqueryvetScenario("sql-builders-same-line-syntax", readThrough, unqueryvetConfig("unqueryvet", "", "issues:\n  max-same-issues: 0\n"), "without types the same lines keep only the SQL strings", same...),
		unqueryvetScenario("sql-builders-v1-settings", readThrough+" v1-config", "output:\n  show-stats: true\nlinters:\n  disable-all: true\n  enable: [unqueryvet, errcheck]\nlinters-settings:\n  unqueryvet:\n    check-sql-builders: false\n", "golangci-lint migrate drops the unqueryvet settings of a v1 config, so check-sql-builders: false is lost and the SQL builder checks fire"),
		unqueryvetScenario("migrated-typed", "migrated", typedNoCap, "the configuration vxc migrate writes for unqueryvet next to errcheck runs every SQL builder check, as golangci-lint does", append([]string{".vxlint.yml", migrated(typedNoCap)}, same...)...),
		unqueryvetScenario("migrated-syntax", "migrated", aloneNoCap, "the configuration vxc migrate writes for unqueryvet alone runs no SQL builder check, as golangci-lint does", append([]string{".vxlint.yml", migrated(aloneNoCap)}, same...)...),
	}
}
