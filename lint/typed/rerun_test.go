package typed_test

import (
	"path/filepath"
	"testing"

	"github.com/versatile-sh/vxc/lint/typed"
)

func TestASecondRunOfOneProcessReadsAnEditedDirective(t *testing.T) {
	const (
		plain    = "package dep\n\ntype E struct {\n\tA int\n\t//\n\tB int\n}\n"
		optional = "package dep\n\ntype E struct {\n\tA int\n\t//exhaustruct:optional\n\tB int\n}\n"
	)
	for name, ignore := range map[string]string{"default settings": "", "with settings": `.*\.Ignored`} {
		for _, shared := range []bool{false, true} {
			t.Run(name+map[bool]string{false: "", true: ", types kept between runs"}[shared], func(t *testing.T) {
				var settings map[string]map[string]any
				if ignore != "" {
					settings = map[string]map[string]any{"exhaustruct_v5": {"ignore-patterns": []any{ignore}}}
				}
				dir := t.TempDir()
				keepOutOfUserCache(t, dir)
				dep := filepath.Join(dir, "dep/dep.go")
				writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/m\n\ngo 1.24\n")
				writeFile(t, filepath.Join(dir, "m.go"), "package m\n\nimport \"example.com/m/dep\"\n\nvar _ = dep.E{A: 1}\n\nvar _ = dep.Ignored{}\n")
				writeFile(t, filepath.Join(dir, "dep/ignored.go"), "package dep\n\ntype Ignored struct{ C int }\n")
				as, err := typed.Select([]string{"exhaustruct_v5"})
				if err != nil {
					t.Fatal(err)
				}
				if as, err = typed.Configure(as, settings); err != nil {
					t.Fatal(err)
				}
				for _, own := range settings {
					clear(own)
				}
				var universe *typed.Universe
				if shared {
					universe = typed.NewUniverse()
				}
				ignored := 1
				if settings != nil {
					ignored = 0
				}
				for i, step := range []struct {
					src  string
					want int
				}{{plain, 1}, {optional, 0}, {plain, 1}} {
					writeFile(t, dep, step.src)
					res, err := typed.Run(t.Context(), typed.Options{Dir: dir, Patterns: []string{"./..."}, Analyzers: as, Loader: typed.GoList{}, Workers: 2, Version: "v1", Levers: typed.AllLevers(), Universe: universe})
					if err != nil || len(res.Errors) > 0 {
						t.Fatal(err, res.Errors)
					}
					if len(res.Findings) != step.want+ignored {
						t.Errorf("run %d: %d findings, want %d: %v", i+1, len(res.Findings), step.want+ignored, res.Findings)
					}
				}
			})
		}
	}
}
