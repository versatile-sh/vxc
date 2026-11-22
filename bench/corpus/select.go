// Package corpus builds a manifest of real Go modules from the public module proxy and compares the vxc tools with
// their peers on each one.
package corpus

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"
	"golang.org/x/mod/semver"
)

// Entry is one module of the manifest: what it is, why it was chosen and what it weighs.
type Entry struct {
	Module    string `json:"module"`
	Version   string `json:"version"`
	Why       string `json:"why"`
	Go        string `json:"go"`
	ZipBytes  int64  `json:"zip_bytes"`
	Importers int    `json:"importers,omitempty"`
}

// Key is module@version.
func (e Entry) Key() string { return e.Module + "@" + e.Version }

// Limits of a selection.
type Limits struct {
	MaxZip     int64
	TopN       int
	PerGo      int
	PreMod     int
	Candidates int
}

// DefaultLimits are the selection of the large corpus: about a thousand modules.
func DefaultLimits() Limits {
	return Limits{MaxZip: 60 << 20, TopN: 400, PerGo: 17, PreMod: 50, Candidates: 2500}
}

type proxy struct {
	base  string
	cache string
	c     *http.Client
	mu    sync.Mutex
	tick  <-chan time.Time
}

func newProxy(cache string) *proxy {
	return &proxy{base: "https://proxy.golang.org", cache: cache, c: &http.Client{Timeout: 60 * time.Second}}
}

func (p *proxy) get(ctx context.Context, u string) ([]byte, int, error) {
	key := filepath.Join(p.cache, regexp.MustCompile(`[^A-Za-z0-9._@-]`).ReplaceAllString(u, "_"))
	if len(key) < 240 {
		if b, err := os.ReadFile(key); err == nil {
			return b, 200, nil
		}
	}
	for try := 0; ; try++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			return nil, 0, err
		}
		resp, err := p.c.Do(req)
		if err != nil {
			if try < 3 {
				time.Sleep(time.Second << try)
				continue
			}
			return nil, 0, err
		}
		b, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil && try < 3 {
			continue
		}
		if resp.StatusCode == 200 && len(key) < 240 {
			_ = os.MkdirAll(p.cache, 0o750)
			_ = os.WriteFile(key, b, 0o600)
		}
		if resp.StatusCode >= 500 && try < 3 {
			time.Sleep(time.Second << try)
			continue
		}
		return b, resp.StatusCode, err
	}
}

func (p *proxy) path(mod, suffix string) (string, error) {
	esc, err := module.EscapePath(mod)
	if err != nil {
		return "", err
	}
	return p.base + "/" + esc + "/" + suffix, nil
}

// latest resolves a module path to its newest version and go.mod.
func (p *proxy) latest(ctx context.Context, mod string) (string, []byte, error) {
	u, err := p.path(mod, "@latest")
	if err != nil {
		return "", nil, err
	}
	b, code, err := p.get(ctx, u)
	if err != nil || code != 200 {
		return "", nil, fmt.Errorf("%s @latest: %d %v", mod, code, err)
	}
	var info struct{ Version string }
	if err := json.Unmarshal(b, &info); err != nil {
		return "", nil, err
	}
	m, err := p.mod(ctx, mod, info.Version)
	return info.Version, m, err
}

func (p *proxy) mod(ctx context.Context, mod, ver string) ([]byte, error) {
	esc, err := module.EscapeVersion(ver)
	if err != nil {
		return nil, err
	}
	u, err := p.path(mod, "@v/"+esc+".mod")
	if err != nil {
		return nil, err
	}
	b, code, err := p.get(ctx, u)
	if err != nil || code != 200 {
		return nil, fmt.Errorf("%s@%s .mod: %d %v", mod, ver, code, err)
	}
	return b, nil
}

func (p *proxy) zipSize(ctx context.Context, mod, ver string) int64 {
	esc, _ := module.EscapeVersion(ver)
	u, err := p.path(mod, "@v/"+esc+".zip")
	if err != nil {
		return -1
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodHead, u, nil)
	resp, err := p.c.Do(req)
	if err != nil {
		return -1
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		return -1
	}
	return resp.ContentLength
}

func goDirective(mod []byte) string {
	f, err := modfile.ParseLax("go.mod", mod, nil)
	if err != nil || f.Go == nil {
		return ""
	}
	return f.Go.Version
}

func requires(mod []byte) []string {
	f, err := modfile.ParseLax("go.mod", mod, nil)
	if err != nil {
		return nil
	}
	var out []string
	for _, r := range f.Require {
		out = append(out, r.Mod.Path)
	}
	return out
}

func parallel[T any](n int, items []T, fn func(T)) {
	sem := make(chan struct{}, n)
	var wg sync.WaitGroup
	for _, it := range items {
		sem <- struct{}{}
		wg.Go(func() {
			defer func() { <-sem }()
			fn(it)
		})
	}
	wg.Wait()
}

var importers = regexp.MustCompile(`Known importing modules:</strong>\s*([0-9,]+)`)

func (p *proxy) importedBy(ctx context.Context, mod string) int {
	b, code, err := p.get(ctx, "https://pkg.go.dev/"+mod+"?tab=importedby")
	if err != nil || code != 200 {
		return 0
	}
	m := importers.FindSubmatch(b)
	if m == nil {
		return 0
	}
	n, _ := strconv.Atoi(strings.ReplaceAll(string(m[1]), ",", ""))
	return n
}

// Select builds the manifest and writes it, one JSON object per line, to out; log receives a line per phase.
func Select(ctx context.Context, work, out string, lim Limits, log io.Writer) error {
	p := newProxy(filepath.Join(work, "http"))
	rng := rand.New(rand.NewPCG(20261122, 1))
	picked := map[string]Entry{}
	add := func(e Entry) bool {
		if _, dup := picked[e.Key()]; dup {
			return false
		}
		picked[e.Key()] = e
		return true
	}

	counts := map[string]int{}
	seen := map[string]bool{}
	queue := slices.Clone(seeds)
	var mu sync.Mutex
	for round := 0; round < 4 && len(seen) < lim.Candidates; round++ {
		var batch []string
		for _, m := range queue {
			if !seen[m] && len(seen)+len(batch) < lim.Candidates {
				seen[m] = true
				batch = append(batch, m)
			}
		}
		parallel(12, batch, func(m string) {
			_, mod, err := p.latest(ctx, m)
			if err != nil {
				return
			}
			mu.Lock()
			for _, r := range requires(mod) {
				counts[r]++
			}
			mu.Unlock()
		})
		type kv struct {
			k string
			n int
		}
		var all []kv
		for k, n := range counts {
			all = append(all, kv{k, n})
		}
		sort.Slice(all, func(i, j int) bool { return all[i].n > all[j].n })
		queue = queue[:0]
		for _, e := range all {
			queue = append(queue, e.k)
		}
		fmt.Fprintf(log, "graph round %d: %d go.mod read, %d modules counted\n", round, len(seen), len(counts))
	}
	type kv struct {
		k string
		n int
	}
	var ranked []kv
	for k, n := range counts {
		ranked = append(ranked, kv{k, n})
	}
	sort.Slice(ranked, func(i, j int) bool { return ranked[i].n > ranked[j].n })
	head := ranked[:min(len(ranked), 700)]
	imp := map[string]int{}
	for _, e := range head {
		imp[e.k] = p.importedBy(ctx, e.k)
		time.Sleep(600 * time.Millisecond)
	}
	sort.SliceStable(head, func(i, j int) bool {
		if imp[head[i].k] != imp[head[j].k] {
			return imp[head[i].k] > imp[head[j].k]
		}
		return head[i].n > head[j].n
	})
	fmt.Fprintf(log, "most imported: %d candidates ranked by pkg.go.dev importing modules, then by require count\n", len(head))
	var top []string
	for _, e := range head {
		if len(top) < lim.TopN {
			top = append(top, e.k)
		}
	}
	resolve := func(mods []string, why func(string) string) {
		parallel(12, mods, func(m string) {
			v, mod, err := p.latest(ctx, m)
			if err != nil {
				return
			}
			e := Entry{Module: m, Version: v, Why: why(m), Go: goDirective(mod), Importers: imp[m]}
			mu.Lock()
			add(e)
			mu.Unlock()
		})
	}
	resolve(top, func(m string) string {
		return fmt.Sprintf("most imported: %d importing modules, required by %d of the seed graph", imp[m], counts[m])
	})

	var kindNames []string
	for k := range kinds {
		kindNames = append(kindNames, k)
	}
	sort.Strings(kindNames)
	for _, k := range kindNames {
		resolve(kinds[k], func(string) string { return "kind: " + k })
	}
	fmt.Fprintf(log, "kinds: %d modules so far\n", len(picked))

	// oldest versions of the most imported modules: pre-modules code and old go directives
	var old []string
	old = append(old, top[:min(len(top), 200)]...)
	rng.Shuffle(len(old), func(i, j int) { old[i], old[j] = old[j], old[i] })
	n := 0
	parallel(12, old, func(m string) {
		mu.Lock()
		if n >= lim.PreMod*2 {
			mu.Unlock()
			return
		}
		mu.Unlock()
		u, err := p.path(m, "@v/list")
		if err != nil {
			return
		}
		b, code, err := p.get(ctx, u)
		if err != nil || code != 200 {
			return
		}
		vs := strings.Fields(string(b))
		var rel []string
		for _, v := range vs {
			if semver.IsValid(v) && semver.Prerelease(v) == "" {
				rel = append(rel, v)
			}
		}
		if len(rel) == 0 {
			return
		}
		semver.Sort(rel)
		mod, err := p.mod(ctx, m, rel[0])
		if err != nil {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if add(Entry{Module: m, Version: rel[0], Go: goDirective(mod), Why: "oldest release of a most imported module (pre-modules or early go directive)", Importers: imp[m]}) {
			n++
		}
	})
	fmt.Fprintf(log, "oldest releases: %d\n", n)

	// age strata sampled from the module index
	type cand struct{ Path, Version string }
	var pool []cand
	start := time.Date(2019, 4, 10, 0, 0, 0, 0, time.UTC)
	var months []time.Time
	for t := start; t.Before(time.Now()); t = t.AddDate(0, 1, 0) {
		months = append(months, t.Add(time.Duration(rng.IntN(27*24))*time.Hour))
		if t.After(time.Now().AddDate(-1, 0, 0)) {
			months = append(months, t.Add(time.Duration(rng.IntN(27*24))*time.Hour))
		}
	}
	parallel(6, months, func(t time.Time) {
		u := "https://index.golang.org/index?limit=150&since=" + url.QueryEscape(t.Format(time.RFC3339))
		b, code, err := p.get(ctx, u)
		if err != nil || code != 200 {
			return
		}
		sc := bufio.NewScanner(strings.NewReader(string(b)))
		var got []cand
		for sc.Scan() {
			var c cand
			if json.Unmarshal(sc.Bytes(), &c) == nil && c.Path != "" {
				got = append(got, c)
			}
		}
		mu.Lock()
		pool = append(pool, got...)
		mu.Unlock()
	})
	rng.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	fmt.Fprintf(log, "index sample: %d candidates\n", len(pool))
	bucket := map[string]int{}
	for _, e := range picked {
		bucket[minor(e.Go)]++
	}
	want := func(b string) bool {
		if b == "none" {
			return bucket[b] < lim.PreMod
		}
		return bucket[b] < lim.PerGo
	}
	var batch []cand
	flush := func() {
		parallel(12, batch, func(c cand) {
			mod, err := p.mod(ctx, c.Path, c.Version)
			if err != nil {
				return
			}
			g := goDirective(mod)
			mu.Lock()
			defer mu.Unlock()
			if want(minor(g)) && add(Entry{Module: c.Path, Version: c.Version, Go: g, Why: "age stratum: go " + minorLabel(g)}) {
				bucket[minor(g)]++
			}
		})
		batch = batch[:0]
	}
	for _, c := range pool {
		batch = append(batch, c)
		if len(batch) == 48 {
			flush()
		}
	}
	flush()
	fmt.Fprintf(log, "age strata: %v\n", bucket)

	// sizes and the final filter
	var all []Entry
	for _, e := range picked {
		all = append(all, e)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].Key() < all[j].Key() })
	sized := make([]Entry, len(all))
	var idx []int
	for i := range all {
		idx = append(idx, i)
	}
	parallel(12, idx, func(i int) {
		e := all[i]
		e.ZipBytes = p.zipSize(ctx, e.Module, e.Version)
		sized[i] = e
	})
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	kept, dropped := 0, 0
	for _, e := range sized {
		if e.ZipBytes <= 0 || e.ZipBytes > lim.MaxZip {
			dropped++
			continue
		}
		kept++
		if err := enc.Encode(e); err != nil {
			return err
		}
	}
	fmt.Fprintf(log, "manifest: %d modules kept, %d dropped (no zip or over %d MB)\n", kept, dropped, lim.MaxZip>>20)
	return nil
}

func minor(g string) string {
	if g == "" {
		return "none"
	}
	parts := strings.Split(g, ".")
	if len(parts) < 2 {
		return g
	}
	return parts[0] + "." + parts[1]
}

func minorLabel(g string) string {
	if g == "" {
		return "directive absent (pre-modules or go.mod without it)"
	}
	return minor(g)
}
