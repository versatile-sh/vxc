package probe

import (
	"fmt"
	"go/scanner"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/versatile-sh/go-versatile/internal/scan"
	"github.com/versatile-sh/go-versatile/port"
)

// ScanEngine names the tokenizer a Scan run measures.
type ScanEngine string

const (
	// ScanCustom is internal/scan.
	ScanCustom ScanEngine = "custom"
	// ScanStd is go/scanner with comments, one token.FileSet per worker.
	ScanStd ScanEngine = "std"
)

// Scanned is the outcome of one tokenizing pass over every file.
type Scanned struct {
	Engine  ScanEngine
	Files   int
	Bytes   int64
	Tokens  int64
	Elapsed time.Duration
	Mallocs uint64
	GC      GC
}

// MBPerSec returns the throughput in megabytes per second.
func (r Scanned) MBPerSec() float64 { return float64(r.Bytes) / 1e6 / r.Elapsed.Seconds() }

// TokensPerSec returns tokens per second.
func (r Scanned) TokensPerSec() float64 { return float64(r.Tokens) / r.Elapsed.Seconds() }

// NsPerToken returns nanoseconds of wall time per token.
func (r Scanned) NsPerToken() float64 { return float64(r.Elapsed.Nanoseconds()) / float64(r.Tokens) }

// GoFiles lists every .go file under dir, vendor and testdata included.
func GoFiles(dir string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(path, ".go") {
			files = append(files, path)
		}
		return err
	})
	return files, err
}

// Scan reads every file into memory, tokenizes them once untimed to warm up, then once timed with workers goroutines.
func Scan(now port.Clock, files []string, engine ScanEngine, workers int) (Scanned, error) {
	srcs := make([][]byte, len(files))
	res := Scanned{Engine: engine, Files: len(files)}
	for i, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return Scanned{}, err
		}
		srcs[i] = b
		res.Bytes += int64(len(b))
	}
	if engine != ScanCustom && engine != ScanStd {
		return Scanned{}, fmt.Errorf("unknown scan engine %q", engine)
	}
	scanPass(srcs, engine, workers)
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	gcBefore := ReadGC()
	start := now()
	res.Tokens = scanPass(srcs, engine, workers)
	res.Elapsed = now().Sub(start)
	runtime.ReadMemStats(&after)
	res.GC = ReadGC().Sub(gcBefore)
	res.Mallocs = after.Mallocs - before.Mallocs
	return res, nil
}

func scanPass(srcs [][]byte, engine ScanEngine, workers int) int64 {
	var next, total atomic.Int64
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			var n int64
			if engine == ScanCustom {
				n = scanCustom(srcs, &next)
			} else {
				n = scanStd(srcs, &next)
			}
			total.Add(n)
		})
	}
	wg.Wait()
	return total.Load()
}

func scanCustom(srcs [][]byte, next *atomic.Int64) int64 {
	var s scan.Scanner
	var n int64
	for i := int(next.Add(1) - 1); i < len(srcs); i = int(next.Add(1) - 1) {
		if err := s.Scan(srcs[i]); err == nil {
			n += int64(s.Len())
		}
	}
	return n
}

func scanStd(srcs [][]byte, next *atomic.Int64) int64 {
	fset := token.NewFileSet()
	var n int64
	for i := int(next.Add(1) - 1); i < len(srcs); i = int(next.Add(1) - 1) {
		file := fset.AddFile("", -1, len(srcs[i]))
		var s scanner.Scanner
		s.Init(file, srcs[i], nil, scanner.ScanComments)
		for {
			n++
			if _, tok, _ := s.Scan(); tok == token.EOF {
				break
			}
		}
	}
	return n
}
