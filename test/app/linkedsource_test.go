package app_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestAnAssemblyFileOrHeaderBehindALinkIsASource(t *testing.T) {
	if runtime.GOARCH != "amd64" {
		t.Skip("amd64 assembly")
	}
	const asm = "#include \"textflag.h\"\nINCLUDE\nTEXT ·V(SB), NOSPLIT, $0-8\n\tMOVQ $VALUE, ret+0(FP)\n\tRET\n"
	for _, c := range []struct {
		name, link, target, was, now string
		files                        map[string]string
	}{
		{"assembly", "p/v_amd64.s", "shared/v.s", strings.NewReplacer("INCLUDE", "", "VALUE", "1").Replace(asm), strings.NewReplacer("INCLUDE", "", "VALUE", "2").Replace(asm), nil},
		{"header", "p/v.h", "shared/v.h", "#define VALUE 1\n", "#define VALUE 2\n", map[string]string{"p/v_amd64.s": strings.Replace(asm, "INCLUDE", "#include \"v.h\"", 1)}},
	} {
		for _, build := range []string{"go", "scheduled"} {
			t.Run(c.name+" "+build, func(t *testing.T) {
				dir := coverRepo(t, map[string]string{
					"go.mod": modOf, c.target: c.was, "p/p.go": "package p\n\nfunc V() int64\n",
					"p/p_test.go": "package p\n\nimport \"testing\"\n\nfunc TestV(t *testing.T) {\n\tif V() != 1 {\n\t\tt.Fatal(V())\n\t}\n}\n",
				})
				write(t, dir, c.files)
				if err := os.Symlink(filepath.Join("..", filepath.FromSlash(c.target)), filepath.Join(dir, filepath.FromSlash(c.link))); err != nil {
					t.Fatal(err)
				}
				if first, again, out := answers(t, dir, "-build", build); first != 0 || again != 0 || !strings.Contains(out, "(cached)") {
					t.Fatalf("codes %d and %d, want a pass and its replay\n%s", first, again, out)
				}
				write(t, dir, map[string]string{c.target: c.now})
				if first, again, out := answers(t, dir, "-build", build); first == 0 || again == 0 {
					t.Errorf("codes %d and %d after a change of %s, want two failures\n%s", first, again, c.target, out)
				}
			})
		}
	}
}
