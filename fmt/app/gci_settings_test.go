package app_test

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/fmt/app"
)

const gciSettingsSource = "package m\n\nimport (\n\t\"strings\"\n\t// prefix comment on y\n\ty \"github.com/third/y\" // inline comment on y\n\t_ \"github.com/third/y/blank\"\n\t. \"github.com/third/y/dot\"\n\t\"example.com/m/inner\"\n\t\"fmt\" // fmt inline\n\t\"github.com/third/z\"\n\t_ \"github.com/a/blank\"\n\tzz \"github.com/third/z/zz\"\n\t\"github.com/other/w\"\n\t_ \"embed\"\n\t. \"math\"\n\talias2 \"example.com/m/b\"\n\t. \"github.com/a/dot\"\n\t\"github.com/aaa/first\"\n\t\"bytes\"\n)\n"

var gciSettingsCases = []struct {
	name, settings, want string
	line                 int
}{
	{"default", "",
		"package m\n\nimport (\n\t\"bytes\"\n\t_ \"embed\"\n\t\"fmt\" // fmt inline\n\t. \"math\"\n\t\"strings\"\n\n\talias2 \"example.com/m/b\"\n\t\"example.com/m/inner\"\n\t_ \"github.com/a/blank\"\n\t. \"github.com/a/dot\"\n\t\"github.com/aaa/first\"\n\t\"github.com/other/w\"\n\t// prefix comment on y\n\ty \"github.com/third/y\" // inline comment on y\n\t_ \"github.com/third/y/blank\"\n\t. \"github.com/third/y/dot\"\n\t\"github.com/third/z\"\n\tzz \"github.com/third/z/zz\"\n)\n", 3},
	{"every section kind in the default order", "      sections: [standard, default, prefix(github.com/third), blank, dot, alias, localmodule]\n",
		"package m\n\nimport (\n\t\"bytes\"\n\t\"fmt\" // fmt inline\n\t\"strings\"\n\n\t\"github.com/aaa/first\"\n\t\"github.com/other/w\"\n\n\t\"github.com/third/z\"\n\n\t_ \"embed\"\n\t_ \"github.com/a/blank\"\n\t_ \"github.com/third/y/blank\"\n\n\t. \"github.com/a/dot\"\n\t. \"github.com/third/y/dot\"\n\t. \"math\"\n\n\t// prefix comment on y\n\ty \"github.com/third/y\" // inline comment on y\n\tzz \"github.com/third/z/zz\"\n\n\talias2 \"example.com/m/b\"\n\t\"example.com/m/inner\"\n)\n", 4},
	{"every section kind in a custom order", "      sections: [localmodule, alias, dot, blank, prefix(github.com/third), default, standard]\n      custom-order: true\n",
		"package m\n\nimport (\n\talias2 \"example.com/m/b\"\n\t\"example.com/m/inner\"\n\n\t// prefix comment on y\n\ty \"github.com/third/y\" // inline comment on y\n\tzz \"github.com/third/z/zz\"\n\n\t. \"github.com/a/dot\"\n\t. \"github.com/third/y/dot\"\n\t. \"math\"\n\n\t_ \"embed\"\n\t_ \"github.com/a/blank\"\n\t_ \"github.com/third/y/blank\"\n\n\t\"github.com/third/z\"\n\n\t\"github.com/aaa/first\"\n\t\"github.com/other/w\"\n\n\t\"bytes\"\n\t\"fmt\" // fmt inline\n\t\"strings\"\n)\n", 4},
	{"a custom list sorted without custom-order", "      sections: [localmodule, alias, dot, blank, prefix(github.com/third), default, standard]\n",
		"package m\n\nimport (\n\t\"bytes\"\n\t\"fmt\" // fmt inline\n\t\"strings\"\n\n\t\"github.com/aaa/first\"\n\t\"github.com/other/w\"\n\n\t\"github.com/third/z\"\n\n\t_ \"embed\"\n\t_ \"github.com/a/blank\"\n\t_ \"github.com/third/y/blank\"\n\n\t. \"github.com/a/dot\"\n\t. \"github.com/third/y/dot\"\n\t. \"math\"\n\n\t// prefix comment on y\n\ty \"github.com/third/y\" // inline comment on y\n\tzz \"github.com/third/z/zz\"\n\n\talias2 \"example.com/m/b\"\n\t\"example.com/m/inner\"\n)\n", 4},
	{"no-inline-comments", "      no-inline-comments: true\n",
		"package m\n\nimport (\n\t\"bytes\"\n\t_ \"embed\"\n\t\"fmt\" // fmt inline\n\t. \"math\"\n\t\"strings\"\n\n\talias2 \"example.com/m/b\"\n\t\"example.com/m/inner\"\n\t_ \"github.com/a/blank\"\n\t. \"github.com/a/dot\"\n\t\"github.com/aaa/first\"\n\t\"github.com/other/w\"\n\t// prefix comment on y\n\ty \"github.com/third/y\" // inline comment on y\n\t_ \"github.com/third/y/blank\"\n\t. \"github.com/third/y/dot\"\n\t\"github.com/third/z\"\n\tzz \"github.com/third/z/zz\"\n)\n", 3},
	{"no-prefix-comments", "      no-prefix-comments: true\n",
		"package m\n\nimport (\n\t\"bytes\"\n\t_ \"embed\"\n\t\"fmt\" // fmt inline\n\t. \"math\"\n\t\"strings\"\n\n\talias2 \"example.com/m/b\"\n\t\"example.com/m/inner\"\n\t_ \"github.com/a/blank\"\n\t. \"github.com/a/dot\"\n\t\"github.com/aaa/first\"\n\t\"github.com/other/w\"\n\t// prefix comment on y\n\ty \"github.com/third/y\" // inline comment on y\n\t_ \"github.com/third/y/blank\"\n\t. \"github.com/third/y/dot\"\n\t\"github.com/third/z\"\n\tzz \"github.com/third/z/zz\"\n)\n", 3},
	{"no-lex-order", "      sections: [standard, default, prefix(github.com/third), prefix(github.com/other), blank, dot]\n      no-lex-order: true\n",
		"package m\n\nimport (\n\t\"bytes\"\n\t\"fmt\" // fmt inline\n\t\"strings\"\n\n\talias2 \"example.com/m/b\"\n\t\"example.com/m/inner\"\n\t\"github.com/aaa/first\"\n\n\t// prefix comment on y\n\ty \"github.com/third/y\" // inline comment on y\n\t\"github.com/third/z\"\n\tzz \"github.com/third/z/zz\"\n\n\t\"github.com/other/w\"\n\n\t_ \"embed\"\n\t_ \"github.com/a/blank\"\n\t_ \"github.com/third/y/blank\"\n\n\t. \"github.com/a/dot\"\n\t. \"github.com/third/y/dot\"\n\t. \"math\"\n)\n", 3},
	{"no-lex-order with custom-order", "      sections: [dot, prefix(github.com/third), prefix(github.com/other), blank, standard, default]\n      custom-order: true\n      no-lex-order: true\n",
		"package m\n\nimport (\n\t. \"github.com/a/dot\"\n\t. \"github.com/third/y/dot\"\n\t. \"math\"\n\n\t// prefix comment on y\n\ty \"github.com/third/y\" // inline comment on y\n\t\"github.com/third/z\"\n\tzz \"github.com/third/z/zz\"\n\n\t\"github.com/other/w\"\n\n\t_ \"embed\"\n\t_ \"github.com/a/blank\"\n\t_ \"github.com/third/y/blank\"\n\n\t\"bytes\"\n\t\"fmt\" // fmt inline\n\t\"strings\"\n\n\talias2 \"example.com/m/b\"\n\t\"example.com/m/inner\"\n\t\"github.com/aaa/first\"\n)\n", 4},
	{"a prefix section with several prefixes", "      sections:\n        - standard\n        - default\n        - prefix(github.com/third,github.com/other)\n        - prefix(example.com)\n",
		"package m\n\nimport (\n\t\"bytes\"\n\t_ \"embed\"\n\t\"fmt\" // fmt inline\n\t. \"math\"\n\t\"strings\"\n\n\t_ \"github.com/a/blank\"\n\t. \"github.com/a/dot\"\n\t\"github.com/aaa/first\"\n\n\talias2 \"example.com/m/b\"\n\t\"example.com/m/inner\"\n\n\t\"github.com/other/w\"\n\t// prefix comment on y\n\ty \"github.com/third/y\" // inline comment on y\n\t_ \"github.com/third/y/blank\"\n\t. \"github.com/third/y/dot\"\n\t\"github.com/third/z\"\n\tzz \"github.com/third/z/zz\"\n)\n", 3},
	{"gitea's sections", "      custom-order: true\n      sections: [standard, prefix(gitea.dev), blank, default]\n",
		"package m\n\nimport (\n\t\"bytes\"\n\t\"fmt\" // fmt inline\n\t. \"math\"\n\t\"strings\"\n\n\t_ \"embed\"\n\t_ \"github.com/a/blank\"\n\t_ \"github.com/third/y/blank\"\n\n\talias2 \"example.com/m/b\"\n\t\"example.com/m/inner\"\n\t. \"github.com/a/dot\"\n\t\"github.com/aaa/first\"\n\t\"github.com/other/w\"\n\t// prefix comment on y\n\ty \"github.com/third/y\" // inline comment on y\n\t. \"github.com/third/y/dot\"\n\t\"github.com/third/z\"\n\tzz \"github.com/third/z/zz\"\n)\n", 3},
	{"fiber's sections", "      sections: [standard, prefix(github.com/gofiber/fiber), default, blank, dot]\n      custom-order: true\n",
		"package m\n\nimport (\n\t\"bytes\"\n\t\"fmt\" // fmt inline\n\t\"strings\"\n\n\talias2 \"example.com/m/b\"\n\t\"example.com/m/inner\"\n\t\"github.com/aaa/first\"\n\t\"github.com/other/w\"\n\t// prefix comment on y\n\ty \"github.com/third/y\" // inline comment on y\n\t\"github.com/third/z\"\n\tzz \"github.com/third/z/zz\"\n\n\t_ \"embed\"\n\t_ \"github.com/a/blank\"\n\t_ \"github.com/third/y/blank\"\n\n\t. \"github.com/a/dot\"\n\t. \"github.com/third/y/dot\"\n\t. \"math\"\n)\n", 3},
	{"both comment options in a custom order", "      sections: [localmodule, standard, default]\n      no-inline-comments: true\n      no-prefix-comments: true\n      custom-order: true\n",
		"package m\n\nimport (\n\talias2 \"example.com/m/b\"\n\t\"example.com/m/inner\"\n\n\t\"bytes\"\n\t_ \"embed\"\n\t\"fmt\" // fmt inline\n\t. \"math\"\n\t\"strings\"\n\n\t_ \"github.com/a/blank\"\n\t. \"github.com/a/dot\"\n\t\"github.com/aaa/first\"\n\t\"github.com/other/w\"\n\t// prefix comment on y\n\ty \"github.com/third/y\" // inline comment on y\n\t_ \"github.com/third/y/blank\"\n\t. \"github.com/third/y/dot\"\n\t\"github.com/third/z\"\n\tzz \"github.com/third/z/zz\"\n)\n", 3},
	{"overlapping prefixes", "      sections: [standard, prefix(github.com/third/z), prefix(github.com/third), default]\n      custom-order: true\n",
		"package m\n\nimport (\n\t\"bytes\"\n\t_ \"embed\"\n\t\"fmt\" // fmt inline\n\t. \"math\"\n\t\"strings\"\n\n\t\"github.com/third/z\"\n\tzz \"github.com/third/z/zz\"\n\n\t// prefix comment on y\n\ty \"github.com/third/y\" // inline comment on y\n\t_ \"github.com/third/y/blank\"\n\t. \"github.com/third/y/dot\"\n\n\talias2 \"example.com/m/b\"\n\t\"example.com/m/inner\"\n\t_ \"github.com/a/blank\"\n\t. \"github.com/a/dot\"\n\t\"github.com/aaa/first\"\n\t\"github.com/other/w\"\n)\n", 3},
	{"section names in mixed case", "      sections: [Standard, DEFAULT, Prefix(github.com/other), Blank, Dot]\n      custom-order: true\n",
		"package m\n\nimport (\n\t\"bytes\"\n\t\"fmt\" // fmt inline\n\t\"strings\"\n\n\talias2 \"example.com/m/b\"\n\t\"example.com/m/inner\"\n\t\"github.com/aaa/first\"\n\t// prefix comment on y\n\ty \"github.com/third/y\" // inline comment on y\n\t\"github.com/third/z\"\n\tzz \"github.com/third/z/zz\"\n\n\t\"github.com/other/w\"\n\n\t_ \"embed\"\n\t_ \"github.com/a/blank\"\n\t_ \"github.com/third/y/blank\"\n\n\t. \"github.com/a/dot\"\n\t. \"github.com/third/y/dot\"\n\t. \"math\"\n)\n", 3},
	{"an empty section list with custom-order", "      sections: []\n      custom-order: true\n",
		"package m\n\nimport (\n\t\"bytes\"\n\t_ \"embed\"\n\t\"fmt\" // fmt inline\n\t. \"math\"\n\t\"strings\"\n\n\talias2 \"example.com/m/b\"\n\t\"example.com/m/inner\"\n\t_ \"github.com/a/blank\"\n\t. \"github.com/a/dot\"\n\t\"github.com/aaa/first\"\n\t\"github.com/other/w\"\n\t// prefix comment on y\n\ty \"github.com/third/y\" // inline comment on y\n\t_ \"github.com/third/y/blank\"\n\t. \"github.com/third/y/dot\"\n\t\"github.com/third/z\"\n\tzz \"github.com/third/z/zz\"\n)\n", 3},
	{"a key golangci-lint v2 does not read", "      skip-generated: false\n      custom-order: true\n",
		"package m\n\nimport (\n\t\"bytes\"\n\t_ \"embed\"\n\t\"fmt\" // fmt inline\n\t. \"math\"\n\t\"strings\"\n\n\talias2 \"example.com/m/b\"\n\t\"example.com/m/inner\"\n\t_ \"github.com/a/blank\"\n\t. \"github.com/a/dot\"\n\t\"github.com/aaa/first\"\n\t\"github.com/other/w\"\n\t// prefix comment on y\n\ty \"github.com/third/y\" // inline comment on y\n\t_ \"github.com/third/y/blank\"\n\t. \"github.com/third/y/dot\"\n\t\"github.com/third/z\"\n\tzz \"github.com/third/z/zz\"\n)\n", 3},
}

func TestGciSettingsFormatAndReportAsGolangciLint(t *testing.T) {
	for _, c := range gciSettingsCases {
		t.Run(c.name, func(t *testing.T) {
			cfg := "version: \"2\"\nlinters:\n  default: none\nformatters:\n  enable: [gci]\n  settings:\n    gci:\n" + c.settings
			tr := newTree(t, map[string]string{"a.go": gciSettingsSource, ".golangci.yml": cfg})
			golangci := filepath.Join(tr.dir, ".golangci.yml")
			if got := app.Reproduced(tr.dir, golangci); !slices.Equal(got, []string{"gci"}) {
				t.Fatalf("Reproduced = %v, want [gci]", got)
			}
			out, _, err := tr.run("", "a.go")
			if err != nil || out != c.want {
				t.Fatalf("golangci-lint fmt output differs: %v\ngot:\n%s\nwant:\n%s", err, out, c.want)
			}
			found, err := app.Check(tr.dir, golangci, "gci", "strict")
			if err != nil {
				t.Fatal(err)
			}
			first := 0
			for _, f := range found {
				if first == 0 || f.Pos.Line < first {
					first = f.Pos.Line
				}
			}
			if first != c.line {
				t.Fatalf("first finding on line %d, golangci-lint run reports line %d", first, c.line)
			}
		})
	}
}
