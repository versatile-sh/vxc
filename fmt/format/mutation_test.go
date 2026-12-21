package format_test

import (
	"bytes"
	"context"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	gciconfig "github.com/daixiang0/gci/pkg/config"
	gcilog "github.com/daixiang0/gci/pkg/log"
	gofumpt "mvdan.cc/gofumpt/format"

	"github.com/versatile-sh/vxc/fmt/format"
	"github.com/versatile-sh/vxc/fmt/gomod"
	"github.com/versatile-sh/vxc/fmt/internal/gofmt"
	"github.com/versatile-sh/vxc/fmt/internal/lines"
)

var mutantDecls = []string{
	"var advA interface{} = 1\n",
	"func advF(a int, b int, c string) (x int, err error) { return }\n",
	"func advH(\n\ta int, b int,\n) {\n}\n",
	"func advG(a []int, b int) []int { return a[b:len(a)] }\n",
	"/* block\n   comment\n*/\n",
	"//nospace comment\n",
	"type advT struct {\n\tA int `json:\"a\" yaml:\"aaaaaaaaaaaaaaaaaaa\"`\n\tBbbbbbb string `json:\"b\"`\n}\n",
	"var advL = map[string][]int{\"aaaaaaaaaaaaaaaaaaaaaaaa\": []int{1, 2, 3}, \"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb\": []int{4, 5, 6}, \"c\": nil}\n",
	"const advO = 0755\n",
	"var (\n\tadvS = 1\n)\n",
	"func advI() { var x interface { }; _ = x; /* tail */ }\n",
	"func advU() string { return advMissing.ToUpper(\"a\") }\n",
	"func advV() int { return neighbour.Field }\n",
	"type advE interface{ interface{}; M() }\n",
	"func advN() (n int, err error) {\n\treturn\n}\n",
	"func advB() {\n\tadvG(\n\t\tnil, 1)\n}\n",
	"func advR(a []int, b int) []int {\n\treturn a[b:len(a)]\n}\n",
	"func advC() {\n\tadvF(1,\n\t\t2, \"a\")\n}\n",
	"func advLong(aaaaaaaaaaaaaaaaaaaa string, bbbbbbbbbbbbbbbbbbbbbbbbb map[string]interface{}, cccccccccccccccccc func(int) error) error { return nil }\n",
}

var mutantStmts = []string{
	"\t_ = interface{}(nil)\n", "\n\n", "\t// c\n\n", "\tvar advz = 3; _ = advz\n", "\t/* m\n\tn */\n",
	"\t_ = []*struct{A int}{&struct{A int}{1}}\n", "\tfor _ = range []int{} {}\n",
	"\tif err := error(nil); err != nil {\n\n\t\tpanic(err)\n\n\t}\n",
	"\tadvLong(\"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\", \"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb\", \"cccccccccccccc\", \"ddd\")\n",
}

var (
	declLine   = regexp.MustCompile(`^(func|type|var|const) `)
	importLine = regexp.MustCompile(`^\t(\w+ )?"[\w./-]+"\n$`)
)

func mutate(src string, r *rand.Rand) string {
	l := strings.SplitAfter(src, "\n")
	pick := func(ok func(i int) bool) int {
		var at []int
		for i := range l {
			if ok(i) {
				at = append(at, i)
			}
		}
		if len(at) == 0 {
			return -1
		}
		return at[r.IntN(len(at))]
	}
	insert := func(i int, s string) { l = append(l[:i:i], append([]string{s}, l[i:]...)...) }
	for range 1 + r.IntN(3) {
		i := r.IntN(len(l))
		switch r.IntN(8) {
		case 0:
			if at := pick(func(i int) bool { return declLine.MatchString(l[i]) }); at >= 0 {
				insert(at, mutantDecls[r.IntN(len(mutantDecls))]+[]string{"", "\n"}[r.IntN(2)])
			}
		case 1:
			if at := pick(func(i int) bool { return strings.HasPrefix(l[i], "\t") && strings.HasSuffix(l[i], "{\n") }); at >= 0 {
				insert(at+1, mutantStmts[r.IntN(len(mutantStmts))])
			}
		case 2:
			insert(i, "\n")
		case 3:
			if at := pick(func(i int) bool { return l[i] == "\n" }); at >= 0 {
				l[at] = ""
			}
		case 4:
			l[i] = strings.Replace(l[i], "\t", "  ", 1)
		case 5:
			l[i] = strings.Replace(l[i], ", ", ",", 1)
		case 6:
			a, b := pick(func(i int) bool { return importLine.MatchString(l[i]) }), pick(func(i int) bool { return importLine.MatchString(l[i]) })
			if a >= 0 && r.IntN(2) == 0 {
				l[a] = ""
			} else if a >= 0 {
				l[a], l[b] = l[b], l[a]
			}
		default:
			l[i] = strings.Replace(l[i], "any", "interface{}", 1)
		}
	}
	return strings.Join(l, "")
}

type mutantRun struct {
	t             *testing.T
	pipes, single []*format.Pipeline
	joint         *format.Pipeline
	name          string

	mu     sync.Mutex
	proved [5]int
	fast   []int
}

func newMutantRun(t *testing.T) *mutantRun {
	t.Helper()
	dir := t.TempDir()
	for name, src := range map[string]string{
		"go.mod":       "module example.com/m\n\ngo 1.24\n",
		"neighbour.go": "package neighbours\n\nvar neighbour struct{ Field int }\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	gcilog.InitLogger()
	proj, err := gomod.Load(gomod.Env{}, dir)
	if err != nil {
		t.Fatal(err)
	}
	gci, err := gciconfig.YamlConfig{SectionStrings: []string{"standard", "default", "prefix(github.com/versatile-sh)"}}.Parse()
	if err != nil {
		t.Fatal(err)
	}
	var rules []gofmt.Rule
	for _, s := range []string{"interface{} -> any", "a[b:len(a)] -> a[b:]"} {
		rule, err := gofmt.ParseRule(s)
		if err != nil {
			t.Fatal(err)
		}
		rules = append(rules, rule)
	}
	golines := lines.Default()
	golines.MaxLen = 80
	base := format.Pipeline{Project: proj, Source: &gomod.Source{Project: proj, Index: &gomod.Index{}}, TokenCheck: true}
	with := func(set func(p *format.Pipeline)) *format.Pipeline {
		p := base
		set(&p)
		return &p
	}
	ruled := &format.GoFmt{Simplify: true, Rules: rules}
	extra := &format.GoFumpt{LangVersion: "go1.24", ModulePath: "example.com/m", IgnoreGoMod: true, Extra: gofumpt.Extra{GroupParams: true, ClotheReturns: true, BalanceCalls: true}}
	imports := &format.GoImports{LocalPrefix: "github.com/versatile-sh"}
	run := &mutantRun{t: t, name: filepath.Join(dir, "x.go"), single: []*format.Pipeline{
		with(func(p *format.Pipeline) { p.GoFmt = ruled }),
		with(func(p *format.Pipeline) { p.GoFumpt = extra }),
		with(func(p *format.Pipeline) { p.GoImports = imports }),
		with(func(p *format.Pipeline) { p.Gci = gci }),
		with(func(p *format.Pipeline) { p.Golines = &golines }),
	}}
	run.joint = with(func(p *format.Pipeline) {
		p.GoFmt, p.GoFumpt, p.GoImports, p.Gci, p.Golines = ruled, extra, imports, gci, &golines
	})
	run.pipes = append(run.pipes, run.single...)
	run.pipes = append(run.pipes, run.joint,
		with(func(p *format.Pipeline) { p.GoFmt = &format.GoFmt{Rules: rules}; p.GoImports = imports }),
		with(func(p *format.Pipeline) { p.GoFumpt = &format.GoFumpt{}; p.GoImports = imports }),
	)
	run.fast = make([]int, len(run.pipes))
	return run
}

func (m *mutantRun) format(p *format.Pipeline, c *format.Checker, src []byte, exact bool) (format.Result, string) {
	q := *p
	q.Exact, q.TokenCheck = exact, !exact
	res, err := q.FileWith(context.Background(), c, m.name, src, false, false)
	if err != nil {
		return res, err.Error()
	}
	return res, ""
}

func (m *mutantRun) check(c *format.Checker, id string, src []byte) {
	var unchanged [5]bool
	for i, p := range m.pipes {
		want, wantErr := m.format(p, nil, bytes.Clone(src), true)
		got, gotErr := m.format(p, c, bytes.Clone(src), false)
		if wantErr != gotErr || wantErr == "" && !bytes.Equal(got.Out, want.Out) {
			m.t.Errorf("%s, pipeline %d: the shortcut differs from the formatters (%q, %q)\n%s", id, i, gotErr, wantErr, src)
			return
		}
		if i < len(unchanged) {
			unchanged[i] = wantErr == "" && bytes.Equal(want.Out, src)
		}
		if got.Fast {
			m.mu.Lock()
			m.fast[i]++
			m.mu.Unlock()
		}
	}
	proof := m.joint.Prove(context.Background(), c, m.name, bytes.Clone(src))
	for i, proved := range [5]bool{proof.GoFmt, proof.GoFumpt, proof.GoImports, proof.Gci, proof.Golines} {
		if proved && !unchanged[i] {
			m.t.Errorf("%s: formatter %d is proved clean and changes the file\n%s", id, i, src)
		}
		if proved {
			m.mu.Lock()
			m.proved[i]++
			m.mu.Unlock()
		}
	}
}

func TestShortcutsMatchTheFormattersOnMutatedFiles(t *testing.T) {
	files, err := filepath.Glob("../*/*.go")
	if err != nil || len(files) < 20 {
		t.Fatalf("%d files, %v", len(files), err)
	}
	m := newMutantRun(t)
	for _, decl := range mutantDecls {
		m.check(new(format.Checker), "alone", []byte("package neighbours\n\n"+decl))
	}
	jobs := make(chan string)
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			c := new(format.Checker)
			for path := range jobs {
				raw, err := os.ReadFile(path)
				if err != nil {
					t.Error(err)
					continue
				}
				src := regexp.MustCompile(`(?m)^package \w+$`).ReplaceAllString(string(raw), "package neighbours")
				m.check(c, path, []byte(src))
				for seed := range uint64(mutantSeeds) {
					m.check(c, path, []byte(mutate(src, rand.New(rand.NewPCG(seed, uint64(len(src)))))))
				}
			}
		})
	}
	for _, path := range files {
		if info, err := os.Stat(path); err == nil && info.Size() < 12<<10 {
			jobs <- path
		}
	}
	close(jobs)
	wg.Wait()
	for i, n := range m.proved {
		if n == 0 {
			t.Errorf("formatter %d was never proved clean", i)
		}
	}
	for i, n := range m.fast {
		if n == 0 {
			t.Errorf("pipeline %d never took its shortcut", i)
		}
	}
	t.Logf("proved %v, fast %v", m.proved, m.fast)
}

const mutantSeeds = 6
