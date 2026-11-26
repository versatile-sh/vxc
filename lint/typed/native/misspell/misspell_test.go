package misspell

import (
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	upstream "github.com/golangci/misspell"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func hostedDiffs(s typedapi.MisspellSettings, src string) []diff {
	replace := cached(&hostedReplacers, s, hostedReplacer)
	_, ds := replace(src)
	var out []diff
	for _, d := range ds {
		out = append(out, diff{d.Line, d.Column, d.Original, d.Corrected})
	}
	return out
}

var hostedReplacers, nativeRules sync.Map

func cached[T any](m *sync.Map, s typedapi.MisspellSettings, build func(typedapi.MisspellSettings) T) T {
	key := fmt.Sprintf("%+v", s)
	if v, ok := m.Load(key); ok {
		return v.(T)
	}
	v, _ := m.LoadOrStore(key, build(s))
	return v.(T)
}

func hostedReplacer(s typedapi.MisspellSettings) func(string) (string, []upstream.Diff) {
	r := &upstream.Replacer{Replacements: slices.Clone(upstream.DictMain)}
	switch strings.ToUpper(s.Locale) {
	case "US":
		r.AddRuleList(upstream.DictAmerican)
	case "UK", "GB":
		r.AddRuleList(upstream.DictBritish)
	}
	var extra []string
	for _, w := range s.ExtraWords {
		extra = append(extra, strings.ToLower(w.Typo), strings.ToLower(w.Correction))
	}
	if len(extra) > 0 {
		r.AddRuleList(extra)
	}
	if len(s.IgnoreRules) > 0 {
		r.RemoveRule(s.IgnoreRules)
	}
	r.Compile()
	if strings.EqualFold(s.Mode, "restricted") {
		return r.ReplaceGo
	}
	return r.Replace
}

func nativeDiffs(tb testing.TB, s typedapi.MisspellSettings, src string) []diff {
	tb.Helper()
	r := cached(&nativeRules, s, nativeRule)
	if strings.EqualFold(s.Mode, "restricted") {
		return r.restricted([]byte(src))
	}
	return r.all([]byte(src))
}

func nativeRule(s typedapi.MisspellSettings) *rules {
	list := pairs(mainWords)
	switch strings.ToUpper(s.Locale) {
	case "US":
		list = append(list, pairs(americanWords)...)
	case "UK", "GB":
		list = append(list, pairs(britishWords)...)
	}
	for _, w := range s.ExtraWords {
		list = append(list, strings.ToLower(w.Typo), strings.ToLower(w.Correction))
	}
	if len(s.IgnoreRules) > 0 {
		list = removeRules(list, s.IgnoreRules)
	}
	return compile(list)
}

var settings = []typedapi.MisspellSettings{
	{},
	{Locale: "US"},
	{Locale: "UK"},
	{Mode: "restricted"},
	{Mode: "restricted", Locale: "GB"},
	{ExtraWords: []typedapi.MisspellWord{{Typo: "Recieve", Correction: "Receive"}, {Typo: "colour", Correction: "color"}, {Typo: "ect", Correction: "ect"}}},
	{IgnoreRules: []string{"ECT", "teh", "occured"}, Locale: "US"},
}

func TestWordListsAreUpstreamsExactly(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ got, want []string }{
		"main":     {pairs(mainWords), upstream.DictMain},
		"american": {pairs(americanWords), upstream.DictAmerican},
		"british":  {pairs(britishWords), upstream.DictBritish},
	} {
		if !slices.Equal(c.got, c.want) {
			t.Errorf("the %s word list is not the one of the pinned golangci/misspell: %d entries, upstream has %d", name, len(c.got), len(c.want))
		}
	}
}

var tricky = []string{
	"// F is definately wrong.\n",
	"var s = \"recieve\"\n",
	"// occured and seperate\n",
	"x := \"\\nrecieve\" // \\trecieve and \\\\nrecieve\n",
	"see https://example.com/recieve and http://x.y/seperate?a=teh#occured ftp://occured.com/occured\n",
	"recievehttp://example.com recieve\n",
	"mail a@b.com'recieve and occured@seperate.org recieve\n",
	"mail a@b.com1recieve a@b.co.uk\n",
	"/usr/occured/recieve /tmp/teh (/path/recieve) [/occured/x] //recieve\n",
	"host.occured.com occured.Example.com Teh.example.com recieve.com recieve.txt\n",
	"x'recieve recieve' 'recieve' it's occured don't teh's\n",
	"RECIEVE Recieve recieve rEcieve ReCieve TEH Teh teh tEh\n",
	"selected objects direct protect ect etc. inspect\n",
	"p0enis P0ENIS carnagie-mellon co-incided coca cola nightfa;; on-premise\n",
	"recieve1 1recieve rec1eve recieve_recieve recieve-recieve recieve.recieve recieve,teh\n",
	strings.Repeat("a", 70) + " recieve " + strings.Repeat("recieve", 12) + "\n",
	"foo." + strings.Repeat("a", 70) + "teh occured\n",
	"\\x41recieve \\recieve \\Arecieve \\ teh\n",
	"caf\u00e9 recieve na\u00efve teh \u00e9teh teh\u00e9 日本語recieve\n",
	"no newline at the end recieve",
	"\r\nrecieve\r\n\r\nteh\r\n",
	"antiobiotic antiobiotics acommodate accomodate acheive achive\n",
	"colour color Colour COLOUR behaviour behavior organise organize\n",
	"unmarshalling marshalling cancelled canceled modelling modeled\n",
}

func TestTrickyLinesAreReportedAsUpstreamDoes(t *testing.T) {
	t.Parallel()
	for _, s := range settings {
		for _, line := range tricky {
			src := "package p\n\n// " + line + "func F() {\n\t_ = 1 // " + line + "\n\t" + line + "}\n"
			for _, text := range []string{line, src} {
				if got, want := nativeDiffs(t, s, text), hostedDiffs(s, text); !slices.Equal(got, want) {
					t.Errorf("%+v on %q: native %v, hosted %v", s, text, got, want)
				}
			}
		}
	}
}

func TestEveryTypoIsReportedAsUpstreamDoes(t *testing.T) {
	t.Parallel()
	var words []string
	for _, list := range [][]string{upstream.DictMain, upstream.DictAmerican, upstream.DictBritish} {
		for i := 0; i < len(list); i += 2 {
			words = append(words, list[i])
		}
	}
	for _, s := range settings {
		var b strings.Builder
		for i, w := range words {
			b.WriteString("// " + w + " " + strings.ToUpper(w[:1]) + w[1:] + " x" + w + " " + w + "x\n")
			if i%1500 == 1499 {
				src := b.String()
				if got, want := nativeDiffs(t, s, src), hostedDiffs(s, src); !slices.Equal(got, want) {
					t.Fatalf("%+v: native reports %d, hosted %d, first difference at %v", s, len(got), len(want), firstDifference(got, want))
				}
				b.Reset()
			}
		}
	}
}

func firstDifference(a, b []diff) string {
	for i := range min(len(a), len(b)) {
		if a[i] != b[i] {
			return "native " + a[i].original + " hosted " + b[i].original
		}
	}
	return "length"
}

func TestRandomTextIsReportedAsUpstreamDoes(t *testing.T) {
	t.Parallel()
	pieces := []string{"recieve", "teh", "occured", "seperate", "ect", "Recieve", "RECIEVE", "x", "ab", "foo", " ", " ", "\n", "\n", "\t", "'", "\\", "\\n", "/", "//", ".", ".com", "@", "://", "http", "https", "ftp", "-", "_", "1", "0", "(", ")", "[", "]", ",", "\"", "é", "co-incided", "p0enis", "coca cola", "a@b.co", "colour", "color", "definately"}
	rng := rand.New(rand.NewPCG(1, 2))
	for _, s := range settings {
		for range 4000 {
			var b strings.Builder
			for range 1 + rng.IntN(24) {
				b.WriteString(pieces[rng.IntN(len(pieces))])
			}
			src := b.String()
			if got, want := nativeDiffs(t, s, src), hostedDiffs(s, src); !slices.Equal(got, want) {
				t.Fatalf("%+v on %q: native %v, hosted %v", s, src, got, want)
			}
		}
	}
}

func FuzzReportsAsUpstreamDoes(f *testing.F) {
	for _, line := range tricky {
		f.Add(line)
	}
	f.Fuzz(func(t *testing.T, src string) {
		for _, s := range settings[:2] {
			if got, want := nativeDiffs(t, s, src), hostedDiffs(s, src); !slices.Equal(got, want) {
				t.Fatalf("%+v on %q: native %v, hosted %v", s, src, got, want)
			}
		}
	})
}

func goroot(t *testing.T) string {
	t.Helper()
	out, err := exec.CommandContext(t.Context(), "go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

func corpusRoots(t *testing.T) []string {
	t.Helper()
	repo, err := filepath.Abs(filepath.Join("..", "..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	roots := []string{repo, filepath.Join(goroot(t), "src")}
	if env := os.Getenv("VX_MISSPELL_CORPUS"); env != "" {
		roots = append(roots, filepath.SplitList(env)...)
	}
	return roots
}

func TestCorpusIsReportedAsUpstreamDoes(t *testing.T) {
	if raceEnabled {
		t.Skip("the full-corpus parity check is CPU-bound and runs past the race suite budget; the plain run keeps it")
	}
	roots := corpusRoots(t)
	var files []string
	for _, root := range roots {
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			switch {
			case err != nil:
				return err
			case d.IsDir() && (d.Name() == ".git" || d.Name() == "node_modules"):
				return filepath.SkipDir
			case d.Type().IsRegular() && slices.Contains([]string{".go", ".md", ".mdx", ".txt", ".yml"}, filepath.Ext(path)):
				files = append(files, path)
			}
			return nil
		})
	}
	if len(files) < 100 {
		t.Fatalf("only %d files under %v", len(files), roots)
	}
	compared, reported := 0, 0
	for _, s := range settings {
		for _, path := range files {
			b, err := os.ReadFile(path)
			if err != nil {
				continue
			}
			src := string(b)
			got, want := nativeDiffs(t, s, src), hostedDiffs(s, src)
			if !slices.Equal(got, want) {
				t.Errorf("%+v on %s: native reports %d, hosted %d, first difference %s", s, path, len(got), len(want), firstDifference(got, want))
			}
			compared++
			reported += len(want)
		}
	}
	t.Logf("%d (file, settings) pairs compared, %d misspellings in the hosted output", compared, reported)
	if reported == 0 {
		t.Error("the hosted analyzer reported nothing on the corpus, so nothing was compared")
	}
}

func TestExtraWordErrorsAreGolangciLints(t *testing.T) {
	t.Parallel()
	cases := []struct{ typo, correction, want string }{
		{"", "x", `process extra words: typo ("") and correction ("x") fields should not be empty`},
		{"abc", "", `process extra words: typo ("abc") and correction ("") fields should not be empty`},
		{"ab1c", "abc", `process extra words: the word "ab1c" in the 'typo' field should only contain letters`},
		{"abc", "ab-c", `process extra words: the word "ab-c" in the 'correction' field should only contain letters`},
		{"  ", "x", `process extra words: the word "  " in the 'typo' field should only contain letters`},
		{"abc", "ab c", `process extra words: the word "ab c" in the 'correction' field should only contain letters`},
	}
	for _, c := range cases {
		_, err := New(typedapi.MisspellSettings{ExtraWords: []typedapi.MisspellWord{{Typo: c.typo, Correction: c.correction}}})
		if err == nil || err.Error() != c.want {
			t.Errorf("typo %q correction %q: got %v, want %s", c.typo, c.correction, err, c.want)
		}
	}
}
