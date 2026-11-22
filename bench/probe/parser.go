package probe

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang/shallow"
	"github.com/versatile-sh/vxc/parser/goast"
	"github.com/versatile-sh/vxc/parser/syntax"
)

// ParseEngine names the parser a Parse run measures.
type ParseEngine string

const (
	// ParseVxc is vxc_parser: scan, declarations, comments, lazy bodies, into the node store.
	ParseVxc ParseEngine = "vxc"
	// ParseVxcAll is vxc_parser with every function body parsed, the same work as go/parser.
	ParseVxcAll ParseEngine = "vxc-all"
	// ParseVxcGoAST is vxc_parser followed by the go/ast converter.
	ParseVxcGoAST ParseEngine = "vxc-goast"
	// ParseShallow is today's vxlint path: scan, cut the bodies out of the text, go/parser.
	ParseShallow ParseEngine = "shallow"
	// ParseNone reads the files and parses nothing: the floor a process-level count subtracts.
	ParseNone ParseEngine = "none"
	// ParseGoParser is go/parser on the whole file, bodies included.
	ParseGoParser ParseEngine = "goparser"
)

// ParseEngines lists the engines in the order the comparison prints them.
var ParseEngines = []ParseEngine{ParseVxc, ParseVxcAll, ParseVxcGoAST, ParseShallow, ParseGoParser}

// Parsed is the outcome of one parsing pass over every file.
type Parsed struct {
	Engine     ParseEngine
	Files      int
	Bytes      int64
	Errors     int64
	Elapsed    time.Duration
	Mallocs    uint64
	GC         GC
	PeakRSSKiB int64
}

// MBPerSec returns the throughput in megabytes per second.
func (r Parsed) MBPerSec() float64 { return float64(r.Bytes) / 1e6 / r.Elapsed.Seconds() }

// AllocsPerFile returns heap allocations per file.
func (r Parsed) AllocsPerFile() float64 { return float64(r.Mallocs) / float64(r.Files) }

// ReadSources reads every file into memory.
func ReadSources(files []string) ([][]byte, int64, error) {
	srcs := make([][]byte, len(files))
	var size int64
	for i, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, 0, err
		}
		srcs[i] = b
		size += int64(len(b))
	}
	return srcs, size, nil
}

// Parse parses every file once untimed to warm up, then once timed with workers goroutines.
func Parse(now port.Clock, srcs [][]byte, engine ParseEngine, workers int) (Parsed, error) {
	res := Parsed{Engine: engine, Files: len(srcs)}
	for _, s := range srcs {
		res.Bytes += int64(len(s))
	}
	if ParsePass(srcs, engine, workers) < 0 {
		return Parsed{}, fmt.Errorf("unknown parse engine %q", engine)
	}
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	gcBefore := ReadGC()
	start := now()
	res.Errors = ParsePass(srcs, engine, workers)
	res.Elapsed = now().Sub(start)
	runtime.ReadMemStats(&after)
	res.GC = ReadGC().Sub(gcBefore)
	res.Mallocs = after.Mallocs - before.Mallocs
	res.PeakRSSKiB = PeakRSSKiB()
	return res, nil
}

// ParsePass parses every file once with workers goroutines and returns the number of files that failed, or -1 for an
// unknown engine.
func ParsePass(srcs [][]byte, engine ParseEngine, workers int) int64 {
	var one func() func([]byte) bool
	switch engine {
	case ParseVxc:
		one = func() func([]byte) bool {
			var p syntax.Parser
			return func(src []byte) bool { _, err := p.Parse(src); return err == nil }
		}
	case ParseVxcAll:
		one = func() func([]byte) bool {
			p := syntax.Parser{Bodies: syntax.All}
			return func(src []byte) bool { _, err := p.Parse(src); return err == nil }
		}
	case ParseVxcGoAST:
		one = func() func([]byte) bool {
			var p syntax.Parser
			fset := token.NewFileSet()
			return func(src []byte) bool {
				f, err := p.Parse(src)
				if err == nil {
					_ = goast.Convert(fset, "f.go", f)
				}
				return err == nil
			}
		}
	case ParseShallow:
		one = func() func([]byte) bool {
			var p shallow.Parser
			fset := token.NewFileSet()
			none := func(*ast.File) port.Need { return port.Need{} }
			return func(src []byte) bool { _, _, err := p.Parse(fset, "f.go", src, none); return err == nil }
		}
	case ParseNone:
		one = func() func([]byte) bool { return func([]byte) bool { return true } }
	case ParseGoParser:
		one = func() func([]byte) bool {
			fset := token.NewFileSet()
			return func(src []byte) bool {
				_, err := parser.ParseFile(fset, "f.go", src, parser.ParseComments|parser.SkipObjectResolution)
				return err == nil
			}
		}
	default:
		return -1
	}
	var next, failed atomic.Int64
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			parse := one()
			for i := int(next.Add(1) - 1); i < len(srcs); i = int(next.Add(1) - 1) {
				if !parse(srcs[i]) {
					failed.Add(1)
				}
			}
		})
	}
	wg.Wait()
	return failed.Load()
}
