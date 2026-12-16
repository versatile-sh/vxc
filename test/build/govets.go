package build

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
)

const (
	actionIDPrefix = 15
	vetTakes       = time.Minute
)

const (
	vetForFacts   = "vetxonly true\n"
	vetForReports = "vetxonly false\n"
	vetForEither  = ""
)

type goVets struct {
	cache, salt, tool string
	v                 *vetter
	holds             *GoHolds
	same              func(path string) bool
	taken, clean      atomic.Int32

	mu    sync.Mutex
	known map[string]string
	dirs  map[string][]os.DirEntry
}

func (s *schedBatch) goVetsFor(v *vetter, toolID string) *goVets {
	if s == nil || s.holds == nil {
		return nil
	}
	salt, _, _ := strings.Cut(strings.ReplaceAll(s.env["GOVERSION"], "-X:", " X:"), " X:")
	return &goVets{cache: s.env["GOCACHE"], salt: salt, tool: toolID, v: v, holds: s.holds, same: func(path string) bool { n := s.graph.nodes[path]; return n != nil && s.held(n) != "" }, known: map[string]string{}, dirs: map[string][]os.DirEntry{}}
}

func (g *goVets) result(path string, facts map[string]vetx, excluded []string, reports bool) ([]byte, bool) {
	if g == nil || !g.same(path) {
		return nil, false
	}
	g.mu.Lock()
	for _, imp := range vettedImports(path, g.holds.all[path].Imports) {
		if g.output(imp) != facts[plain(imp)].sum {
			g.mu.Unlock()
			return nil, false
		}
	}
	out := ""
	if reports {
		var at time.Time
		if out, at = g.entry(g.action(path, vetForReports)); slices.ContainsFunc(excluded, func(f string) bool { return youngerThan(f, at) }) {
			out = ""
		}
	} else {
		out = g.output(path)
	}
	g.mu.Unlock()
	if out == "" {
		return nil, false
	}
	data, err := readFile(filepath.Join(g.cache, out[:2], out+"-d"))
	if err != nil || sumOf(data) != out {
		return nil, false
	}
	if reports {
		g.clean.Add(1)
	} else {
		g.taken.Add(1)
	}
	return data, true
}

func youngerThan(file string, at time.Time) bool {
	_, err := os.Stat(file)
	return err != nil || cache.ChangedSince(file, at.Add(-vetTakes))
}

func (g *goVets) output(path string) string {
	if out, ok := g.known[path]; ok {
		return out
	}
	g.known[path] = ""
	for _, kind := range []string{vetForFacts, vetForReports, vetForEither} {
		if out, _ := g.entry(g.action(path, kind)); out != "" {
			g.known[path] = out
			break
		}
	}
	return g.known[path]
}

func (g *goVets) action(path, kind string) string {
	l, ok := g.v.listed(path)
	if !ok {
		return ""
	}
	build, ok := g.fullID(g.holds.all[path].BuildID)
	if !ok {
		return ""
	}
	h := sha256.New()
	fmt.Fprintf(h, "%svet %q\n%svetflags %q\npkg %q\n", g.salt, g.tool, kind, g.v.flagsFor(l, false), build)
	for _, imp := range vettedImports(path, g.holds.all[path].Imports) {
		out := g.output(imp)
		if out == "" {
			return ""
		}
		sum, err := hex.DecodeString(out)
		if err != nil || len(sum) < actionIDPrefix {
			return ""
		}
		fmt.Fprintf(h, "vetout %q %s\n", plain(imp), base64.RawURLEncoding.EncodeToString(sum[:actionIDPrefix]))
	}
	return hex.EncodeToString(h.Sum(nil))
}

func vettedImports(path string, imports []string) []string {
	tested, external := "", false
	if name, suffix, variant := strings.Cut(path, " ["); variant {
		tested = strings.TrimSuffix(suffix, ".test]")
		external = name == tested+"_test"
	}
	var out, last []string
	for _, imp := range imports {
		switch {
		case imp == "C" || imp == "unsafe":
		case external && plain(imp) == tested:
			last = append(last, imp)
		default:
			out = append(out, imp)
		}
	}
	return append(out, last...)
}

func (g *goVets) fullID(buildID string) (id [sha256.Size]byte, ok bool) {
	short, _, _ := strings.Cut(buildID, "/")
	raw, err := base64.RawURLEncoding.DecodeString(short)
	if err != nil || len(raw) != actionIDPrefix {
		return id, false
	}
	prefix := hex.EncodeToString(raw)
	entries, ok := g.dirs[prefix[:2]]
	if !ok {
		entries, _ = os.ReadDir(filepath.Join(g.cache, prefix[:2]))
		g.dirs[prefix[:2]] = entries
	}
	for _, e := range entries {
		if name, isEntry := strings.CutSuffix(e.Name(), "-a"); isEntry && strings.HasPrefix(name, prefix) {
			n, err := hex.Decode(id[:], []byte(name))
			return id, err == nil && n == len(id)
		}
	}
	return id, false
}

func (g *goVets) entry(id string) (out string, at time.Time) {
	if id == "" {
		return "", at
	}
	raw, err := readFile(filepath.Join(g.cache, id[:2], id+"-a"))
	if err != nil {
		return "", at
	}
	f := strings.Fields(string(raw))
	if len(f) != 5 || f[0] != "v1" || f[1] != id || len(f[2]) != 2*sha256.Size {
		return "", at
	}
	nanos, err := strconv.ParseInt(f[4], 10, 64)
	if err != nil {
		return "", at
	}
	return f[2], time.Unix(0, nanos)
}
