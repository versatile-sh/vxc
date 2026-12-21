package lines

import (
	"bytes"
	"go/format"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestChunksMatchUpstream(t *testing.T) {
	roots := filepath.SplitList(os.Getenv("LINES_CORPUS"))
	if len(roots) == 0 {
		roots = []string{"../.."}
	}
	var files []string
	for _, root := range roots {
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && strings.HasSuffix(path, ".go") {
				files = append(files, path)
			}
			return nil
		})
	}
	short := Default()
	short.MaxLen = 60
	var mu sync.Mutex
	touched, chunked, differ := 0, 0, 0
	var wg sync.WaitGroup
	next := make(chan string)
	for range 4 {
		wg.Go(func() {
			for path := range next {
				raw, err := os.ReadFile(path)
				if err != nil {
					continue
				}
				src, err := format.Source(raw)
				if err != nil {
					continue
				}
				for _, cfg := range []Config{Default(), short} {
					s := cfg.shortener()
					if s.Untouched(src) {
						continue
					}
					got, ok := processChunks(s, src, cfg)
					mu.Lock()
					touched++
					if ok {
						chunked++
					}
					mu.Unlock()
					if !ok {
						continue
					}
					want, err := Upstream(src, cfg)
					if err != nil || !bytes.Equal(got, want) {
						mu.Lock()
						differ++
						mu.Unlock()
						t.Errorf("%s max %d: chunks differ from golines (%v)", path, cfg.MaxLen, err)
						if dir := os.Getenv("LINES_DUMP"); dir != "" {
							base := filepath.Join(dir, strings.ReplaceAll(path, "/", "_"))
							_ = os.WriteFile(base+".got", got, 0o600)
							_ = os.WriteFile(base+".want", want, 0o600)
						}
					}
				}
			}
		})
	}
	for _, f := range files {
		next <- f
	}
	close(next)
	wg.Wait()
	if chunked < 20 {
		t.Fatalf("%d files, %d runs touched, %d through chunks, %d differ", len(files), touched, chunked, differ)
	}
}

func TestABlockCommentBelowTheHeaderKeepsTheWholeFile(t *testing.T) {
	const long = "var v = f(\"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\", \"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb\")\n"
	cfg := Default()
	for _, tc := range []struct {
		name, src string
		chunked   bool
	}{
		{"none", "package p\n\nvar a = 1\n\n" + long, true},
		{"one line", "package p\n\n/* a */\nvar a = 1\n\n" + long, true},
		{"several lines", "package p\n\n/*\na\n\nb\n*/\nvar a = 1\n\n" + long, false},
	} {
		if _, ok := processChunks(cfg.shortener(), []byte(tc.src), cfg); ok != tc.chunked {
			t.Errorf("%s: chunked = %v, want %v", tc.name, ok, tc.chunked)
		}
	}
}
