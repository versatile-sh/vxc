package app

import (
	"bytes"
	"encoding/binary"
	"errors"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/lint/gocmd"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

const parseMemoSchema = "vxlint-parse-1"

var (
	fileParses atomic.Int64
	fileReads  atomic.Int64
	memoClock  = time.Now
)

type syntaxError struct {
	line, col int
	msg       string
}

type fileFacts struct {
	risk   bool
	syntax []syntaxError
}

type parseSlot struct {
	once  sync.Once
	facts fileFacts
	ok    bool
}

type parseMemo struct {
	run   *cache.Run
	mu    sync.Mutex
	slots map[string]*parseSlot
}

func openParseMemo(dir, root string, noCache bool) *parseMemo {
	m := &parseMemo{slots: map[string]*parseSlot{}}
	if noCache {
		return m
	}
	base, err := typedapi.CacheRoot(dir)
	if err != nil {
		return m
	}
	store, err := cache.Open(filepath.Join(base, "lint"), memoClock)
	if err != nil {
		return m
	}
	binary, err := cache.ExecutableSum(store)
	if err != nil {
		return m
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return m
	}
	m.run = store.Begin(abs, cache.SumOf([]byte(parseMemoSchema), binary[:]))
	m.run.Retain = true
	return m
}

func (m *parseMemo) close() {
	if m != nil && m.run != nil {
		_ = m.run.Close()
	}
}

func (m *parseMemo) facts(path string) (fileFacts, bool) {
	if m == nil {
		return readFacts(path)
	}
	m.mu.Lock()
	s := m.slots[path]
	if s == nil {
		s = &parseSlot{}
		m.slots[path] = s
	}
	m.mu.Unlock()
	s.once.Do(func() { s.facts, s.ok = m.load(path) })
	return s.facts, s.ok
}

func (m *parseMemo) load(path string) (fileFacts, bool) {
	if m.run == nil {
		return readFacts(path)
	}
	p := m.run.Probe(path)
	if p.Known {
		if v, ok := m.run.Get(&p); ok {
			if f, ok := decodeFacts(v); ok {
				return f, true
			}
		}
	}
	src, err := m.run.ReadFile(&p)
	if err != nil {
		return fileFacts{}, false
	}
	fileReads.Add(1)
	m.run.Read(&p, src)
	if v, ok := m.run.Get(&p); ok {
		if f, ok := decodeFacts(v); ok {
			return f, true
		}
	}
	f := parseFacts(path, src)
	m.run.Put(&p, encodeFacts(f))
	return f, true
}

func readFacts(path string) (fileFacts, bool) {
	src, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return fileFacts{}, false
	}
	return parseFacts(path, src), true
}

func parseFacts(path string, src []byte) fileFacts {
	fileParses.Add(1)
	f, err := parser.ParseFile(token.NewFileSet(), path, src, parser.ParseComments|parser.SkipObjectResolution)
	var facts fileFacts
	if list, ok := errors.AsType[scanner.ErrorList](err); ok {
		for _, e := range list {
			facts.syntax = append(facts.syntax, syntaxError{line: e.Pos.Line, col: e.Pos.Column, msg: e.Msg})
		}
	}
	facts.risk = slices.ContainsFunc(gcOnlyDirectives, func(d []byte) bool { return bytes.Contains(src, d) }) ||
		f != nil && slices.ContainsFunc(f.Decls, func(d ast.Decl) bool {
			fn, ok := d.(*ast.FuncDecl)
			return ok && fn.Body == nil
		})
	return facts
}

func encodeFacts(f fileFacts) []byte {
	var b []byte
	if f.risk {
		b = append(b, 1)
	} else {
		b = append(b, 0)
	}
	b = binary.AppendUvarint(b, uint64(len(f.syntax)))
	for _, e := range f.syntax {
		b = binary.AppendVarint(b, int64(e.line))
		b = binary.AppendVarint(b, int64(e.col))
		b = binary.AppendUvarint(b, uint64(len(e.msg)))
		b = append(b, e.msg...)
	}
	return b
}

func decodeFacts(b []byte) (fileFacts, bool) {
	if len(b) == 0 || b[0] > 1 {
		return fileFacts{}, false
	}
	f := fileFacts{risk: b[0] == 1}
	b = b[1:]
	n, k := binary.Uvarint(b)
	if k <= 0 || n > uint64(len(b)) {
		return fileFacts{}, false
	}
	b = b[k:]
	for range n {
		line, k1 := binary.Varint(b)
		if k1 <= 0 {
			return fileFacts{}, false
		}
		col, k2 := binary.Varint(b[k1:])
		if k2 <= 0 {
			return fileFacts{}, false
		}
		l, k3 := binary.Uvarint(b[k1+k2:])
		if k3 <= 0 {
			return fileFacts{}, false
		}
		b = b[k1+k2+k3:]
		if l > uint64(len(b)) || l > math.MaxInt32 || line > math.MaxInt32 || col > math.MaxInt32 {
			return fileFacts{}, false
		}
		f.syntax = append(f.syntax, syntaxError{line: int(line), col: int(col), msg: string(b[:l])})
		b = b[l:]
	}
	return f, len(b) == 0
}

func openGoMemo(dir string, noCache bool) *gocmd.Memo {
	if noCache {
		return nil
	}
	base, err := typedapi.CacheRoot(dir)
	if err != nil {
		return nil
	}
	store, err := cache.Open(filepath.Join(base, "lint"), memoClock)
	if err != nil {
		return nil
	}
	return &gocmd.Memo{Files: store, EnvDir: filepath.Join(base, "load"), Now: memoClock}
}
