//go:build parity

package differ

import (
	"bytes"
	"go/build"
	"go/scanner"
	"go/token"
	"hash/fnv"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

var matrix = []string{"go1.13", "go1.18", "go1.21", "go1.22", "go1.27"}

func matrixLen() int {
	if os.Getenv("VX_PARSER_NO_MATRIX") != "" {
		return 0
	}
	return len(matrix)
}

func TestCorpusMatchesGoParser(t *testing.T) {
	roots := map[string]string{"std": filepath.Join(build.Default.GOROOT, "src"), "goroot-test": filepath.Join(build.Default.GOROOT, "test")}
	if dir := os.Getenv("VX_PARSER_MODCACHE"); dir != "" {
		roots["modcache"] = dir
	}
	if dir := os.Getenv("VX_PARSER_CORPUS"); dir != "" {
		for _, name := range []string{"cobra", "etcd", "prometheus", "hugo", "kubernetes"} {
			roots[name] = filepath.Join(dir, name)
		}
	}
	names := make([]string, 0, len(roots))
	for n := range roots {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			var d Differ
			counts := map[string]int{}
			shown := 0
			err := filepath.WalkDir(roots[name], func(path string, e os.DirEntry, err error) error {
				if err != nil || e.IsDir() || !strings.HasSuffix(path, ".go") {
					return err
				}
				src, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				for _, v := range matrix[:matrixLen()] {
					class, diff := d.CompareVersions(path, src, v)
					counts[v+": "+string(class)]++
					if !class.Explained() {
						if shown < 30 {
							t.Errorf("%s: %s: %s: %s", path, v, class, diff)
						}
						shown++
					}
				}
				for i, m := range mutants(src) {
					class, diff := d.CompareRecognize(path, m)
					counts["mutant: "+string(class)]++
					if !class.Explained() {
						if shown < 30 {
							t.Errorf("%s: mutant %d: %s: %s", path, i, class, diff)
						}
						shown++
					}
				}
				for mode, compare := range map[string]func(string, []byte) (Class, string){"all": d.Compare, "lazy": d.CompareLazy, "on-demand": d.CompareOnDemand, "resolve": d.CompareResolution, "recognize": d.CompareRecognize} {
					class, diff := compare(path, src)
					counts[mode+": "+string(class)]++
					if !class.Explained() {
						if shown < 30 {
							t.Errorf("%s: %s: %s: %s", path, mode, class, diff)
						}
						shown++
					}
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("%s: %v", name, counts)
		})
	}
}

func mutants(src []byte) [][]byte {
	var s scanner.Scanner
	fset := token.NewFileSet()
	s.Init(fset.AddFile("", fset.Base(), len(src)), src, nil, 0)
	var offs []int
	var ends []int
	for {
		pos, tok, lit := s.Scan()
		if tok == token.EOF {
			break
		}
		off := fset.Position(pos).Offset
		n := len(lit)
		if n == 0 {
			n = len(tok.String())
		}
		if tok == token.SEMICOLON && lit == "\n" {
			continue
		}
		offs, ends = append(offs, off), append(ends, off+n)
	}
	if len(offs) == 0 {
		return nil
	}
	h := fnv.New64a()
	h.Write(src)
	x := h.Sum64()
	next := func() int {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
		return int(x >> 1)
	}
	var out [][]byte
	for range 6 {
		i := next() % len(offs)
		j := next() % len(offs)
		var m bytes.Buffer
		switch next() % 3 {
		case 0:
			m.Write(src[:offs[i]])
			m.Write(src[ends[i]:])
		case 1:
			m.Write(src[:offs[i]])
			m.Write(src[offs[j]:ends[j]])
			m.WriteByte(' ')
			m.Write(src[offs[i]:])
		default:
			m.Write(src[:ends[i]])
			m.WriteByte(' ')
			m.Write(src[offs[i]:ends[i]])
			m.Write(src[ends[i]:])
		}
		out = append(out, m.Bytes())
	}
	return out
}
