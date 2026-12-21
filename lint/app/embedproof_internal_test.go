package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEmbedRiskIsProvenAwayOnlyWhenTheCompilerWouldAcceptIt(t *testing.T) {
	const head = "package p\n\nimport \"embed\"\n\nvar _ embed.FS\n\n"
	const blank = "package p\n\nimport _ \"embed\"\n\n"
	for name, tc := range map[string]struct {
		src, mod string
		other    string
		want     bool
	}{
		"string":                 {src: blank + "//go:embed a.txt\nvar s string\n"},
		"bytes":                  {src: blank + "//go:embed a.txt\nvar s []byte\n"},
		"file system":            {src: head + "//go:embed dir *.txt\nvar s embed.FS\n"},
		"grouped":                {src: head + "var (\n\t//go:embed a.txt\n\ts string\n\n\t// S is documented.\n\t//go:embed dir\n\tS embed.FS\n)\n"},
		"no directive":           {src: "package p\n"},
		"old language":           {src: blank + "//go:embed a.txt\nvar s string\n", mod: "module m\n\ngo 1.15\n", want: true},
		"no embed import":        {src: "package p\n\n//go:embed a.txt\nvar s string\n", want: true},
		"no match":               {src: blank + "//go:embed b.txt\nvar s string\n", want: true},
		"two files in a string":  {src: blank + "//go:embed a.txt c.txt\nvar s string\n", want: true},
		"two names":              {src: blank + "//go:embed a.txt\nvar s, u string\n", want: true},
		"initializer":            {src: blank + "//go:embed a.txt\nvar s string = \"\"\n", want: true},
		"own string type":        {src: blank + "type string int\n\n//go:embed a.txt\nvar s string\n", want: true},
		"own type elsewhere":     {src: blank + "//go:embed a.txt\nvar s []byte\n", other: "package p\n\ntype byte int\n", want: true},
		"dot import":             {src: "package p\n\nimport (\n\t_ \"embed\"\n\t. \"m/q\"\n)\n\n//go:embed a.txt\nvar s string\n", want: true},
		"method named string":    {src: blank + "type t int\n\nfunc (t) string() {}\n\n//go:embed a.txt\nvar s string\n"},
		"other type":             {src: blank + "//go:embed a.txt\nvar s int\n", want: true},
		"inside a function":      {src: blank + "func f() {\n\t//go:embed a.txt\n\tvar s string\n\t_ = s\n}\n", want: true},
		"detached":               {src: blank + "//go:embed a.txt\n\nvar s string\n", want: true},
		"on a function":          {src: blank + "//go:embed a.txt\nfunc f() {}\n", want: true},
		"on a group":             {src: blank + "//go:embed a.txt\nvar (\n\ts string\n)\n", want: true},
		"no pattern":             {src: blank + "//go:embed\nvar s string\n", want: true},
		"quoted":                 {src: blank + "//go:embed \"a.txt\"\nvar s string\n"},
		"raw quoted":             {src: blank + "//go:embed `a.txt`\nvar s string\n"},
		"quoted without a match": {src: blank + "//go:embed \"b.txt\"\nvar s string\n", want: true},
		"unbalanced quote":       {src: blank + "//go:embed \"a.txt\nvar s string\n", want: true},
		"text after a quote":     {src: blank + "//go:embed \"a.txt\"x\nvar s string\n", want: true},
		"linkname besides embed": {src: blank + "//go:embed a.txt\nvar s string\n\n//go:linkname f g\nfunc f() {}\n", want: true},
		"bodyless besides embed": {src: blank + "//go:embed a.txt\nvar s string\n\nfunc f()\n", want: true},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			mod := tc.mod
			if mod == "" {
				mod = "module m\n\ngo 1.21\n"
			}
			for file, text := range map[string]string{"go.mod": mod, "p.go": tc.src, "a.txt": "a", "c.txt": "c", "dir/d.txt": "d", "o.go": tc.other} {
				if text == "" {
					continue
				}
				path := filepath.Join(dir, file)
				if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			path := filepath.Join(dir, "p.go")
			if got := (&parseMemo{slots: map[string]*parseSlot{}}).risky(path); got != tc.want {
				t.Fatalf("risky = %v, want %v", got, tc.want)
			}
			facts, _ := readFacts(path)
			back, ok := decodeFacts(encodeFacts(facts))
			if !ok || back.risk != facts.risk || back.shadows != facts.shadows || len(back.embeds) != len(facts.embeds) {
				t.Fatalf("facts do not round-trip: %+v, %+v, %v", facts, back, ok)
			}
		})
	}
}
