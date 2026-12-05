// Package astutil parses each Go file once, either the files of the analysed package or a file of another package a
// directive lookup reaches, and reads positions from the physical file whatever a //line directive says.
package astutil

import (
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"golang.org/x/tools/go/analysis"
)

// ParseCallback receives every file the parser reads for the first time.
type ParseCallback func(fset *token.FileSet, file *ast.File) []analysis.Diagnostic

// FileParser hands each physical file to its callbacks once.
type FileParser struct {
	mu        sync.RWMutex
	parsed    map[string]bool
	callbacks []ParseCallback
}

const parsedCachePrealloc = 64

// NewFileParser returns a parser that has read no file.
func NewFileParser() *FileParser {
	return &FileParser{parsed: make(map[string]bool, parsedCachePrealloc)}
}

// OnFileParsed registers cb for every file parsed from now on.
func (p *FileParser) OnFileParsed(cb ParseCallback) {
	p.callbacks = append(p.callbacks, cb)
}

// ProcessFiles hands the files not seen yet to the callbacks.
func (p *FileParser) ProcessFiles(fset *token.FileSet, files ...*ast.File) []analysis.Diagnostic {
	var allDiags []analysis.Diagnostic
	for _, file := range files {
		filename := PhysicalFilename(fset, file.Pos())
		p.mu.RLock()
		alreadyParsed := p.parsed[filename]
		p.mu.RUnlock()
		if alreadyParsed {
			continue
		}
		p.mu.Lock()
		if p.parsed[filename] {
			p.mu.Unlock()
			continue
		}
		for _, cb := range p.callbacks {
			allDiags = append(allDiags, cb(fset, file)...)
		}
		p.parsed[filename] = true
		p.mu.Unlock()
	}
	return allDiags
}

// PhysicalPosition is the position of pos in the file it was read from.
func PhysicalPosition(fset *token.FileSet, pos token.Pos) token.Position {
	return fset.PositionFor(pos, false)
}

// PhysicalFilename is the name of the file pos was read from.
func PhysicalFilename(fset *token.FileSet, pos token.Pos) string {
	return PhysicalPosition(fset, pos).Filename
}

// PhysicalLine is the line of pos in the file it was read from.
func PhysicalLine(fset *token.FileSet, pos token.Pos) int {
	return PhysicalPosition(fset, pos).Line
}

// ProcessFilename reads filename from disk unless it was seen or lies in GOROOT, and hands it to the callbacks.
func (p *FileParser) ProcessFilename(fset *token.FileSet, filename string) []analysis.Diagnostic {
	if isGoRootFile(filename) {
		return nil
	}
	p.mu.RLock()
	alreadyParsed := p.parsed[filename]
	p.mu.RUnlock()
	if alreadyParsed {
		return nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.parsed[filename] {
		return nil
	}
	p.parsed[filename] = true
	file, ok := parse(fset, filename)
	if !ok {
		return nil
	}
	var allDiags []analysis.Diagnostic
	for _, cb := range p.callbacks {
		allDiags = append(allDiags, cb(fset, file)...)
	}
	return allDiags
}

const goRootPlaceholder = "$GOROOT"

func isGoRootFile(filename string) bool {
	return hasPathPrefix(filename, goRootPlaceholder) || hasPathPrefix(filename, build.Default.GOROOT)
}

func hasPathPrefix(path, prefix string) bool {
	prefix = strings.TrimSuffix(filepath.ToSlash(prefix), "/")
	if prefix == "" {
		return false
	}
	path = filepath.ToSlash(path)
	if !strings.HasPrefix(path, prefix) {
		return false
	}
	rest := path[len(prefix):]
	return rest == "" || rest[0] == '/'
}

func parse(fset *token.FileSet, filename string) (*ast.File, bool) {
	content, err := os.ReadFile(filename)
	if err != nil {
		return nil, false
	}
	file, err := parser.ParseFile(fset, filename, content, parser.ParseComments|parser.SkipObjectResolution)
	return file, err == nil
}
