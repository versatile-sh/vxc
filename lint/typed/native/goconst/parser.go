package goconst

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
)

// StringBuilderPool recycles the string builders used while parsing.
var StringBuilderPool = sync.Pool{
	New: func() interface{} {
		return new(strings.Builder)
	},
}

// FileReaderPool recycles the buffers used to read source files.
var FileReaderPool = sync.Pool{
	New: func() interface{} {

		return make([]byte, 32*1024)
	},
}

// ByteBufferPool recycles the byte buffers used while parsing.
var ByteBufferPool = sync.Pool{
	New: func() interface{} {
		slice := make([]byte, 0, 8*1024)
		return &slice
	},
}

// ExtendedPosPool recycles the position slices collected per string.
var ExtendedPosPool = sync.Pool{
	New: func() interface{} {
		slice := make([]ExtendedPos, 0, 8)
		return &slice
	},
}

// StringInternPool holds the interned copies of the strings seen while parsing.
var StringInternPool = sync.Map{}

// InternString returns the shared copy of s, so repeated strings share one allocation.
func InternString(s string) string {
	if s == "" {
		return ""
	}

	if interned, ok := StringInternPool.Load(s); ok {
		return interned.(string)
	}

	interned := string([]byte(s))
	StringInternPool.Store(interned, interned)
	return interned
}

// GetStringBuilder takes a string builder from the pool.
func GetStringBuilder() *strings.Builder {
	return StringBuilderPool.Get().(*strings.Builder)
}

// PutStringBuilder returns a string builder to the pool.
func PutStringBuilder(sb *strings.Builder) {
	sb.Reset()
	StringBuilderPool.Put(sb)
}

// GetByteBuffer takes a byte buffer from the pool.
func GetByteBuffer() []byte {
	return (*ByteBufferPool.Get().(*[]byte))[:0]
}

// PutByteBuffer returns a byte buffer to the pool.
func PutByteBuffer(buf []byte) {
	bufCopy := make([]byte, 0, cap(buf))
	ByteBufferPool.Put(&bufCopy)
}

// GetExtendedPosBuffer takes a position slice from the pool.
func GetExtendedPosBuffer() []ExtendedPos {
	return (*ExtendedPosPool.Get().(*[]ExtendedPos))[:0]
}

// PutExtendedPosBuffer returns a position slice to the pool.
func PutExtendedPosBuffer(slice []ExtendedPos) {
	sliceCopy := make([]ExtendedPos, 0, cap(slice))
	ExtendedPosPool.Put(&sliceCopy)
}

const (
	testSuffix = "_test.go"
)

// Parser collects the string literals and constants of a source tree.
type Parser struct {
	path, ignore, ignoreStrings string
	ignoreTests, matchConstant  bool
	findDuplicates              bool
	minLength, minOccurrences   int
	numberMin, numberMax        int
	excludeTypes                map[Type]bool
	ignoreFunctions             map[string]struct{}
	ignoreMapKeys               bool
	maxConcurrency              int
	evalConstExpressions        bool

	supportedTokens []token.Token
	supportedKinds  []constant.Kind

	strs        Strings
	consts      Constants
	stringMutex sync.RWMutex
	constMutex  sync.RWMutex

	ignoreRegex        *regexp.Regexp
	ignoreStringsRegex *regexp.Regexp

	stringCount      map[string]int
	stringCountMutex sync.RWMutex

	batchSize      int
	enableBatching bool

	fileSetCache *token.FileSet
	fileSetMutex sync.Mutex
}

// New builds a Parser for the path with the given ignore patterns and options.
func New(path, ignore, ignoreStrings string, ignoreTests, matchConstant, numbers, findDuplicates, evalConstExpressions bool, numberMin, numberMax, minLength, minOccurrences int, excludeTypes map[Type]bool) *Parser {
	supportedTokens := []token.Token{token.STRING}
	supportedKinds := []constant.Kind{constant.String}
	if numbers {
		supportedTokens = append(supportedTokens, token.INT, token.FLOAT)
		supportedKinds = append(supportedKinds, constant.Complex, constant.Float, constant.Int)
	}

	maxConcurrency := runtime.NumCPU()

	var ignoreRegex, ignoreStringsRegex *regexp.Regexp
	var err error

	if ignore != "" {
		ignoreRegex, err = regexp.Compile(ignore)
		if err != nil {
			slog.Warn(fmt.Sprintf("Warning: Invalid ignore regex pattern '%s': %v", ignore, err))
		}
	}

	if ignoreStrings != "" {
		ignoreStringsRegex, err = regexp.Compile(ignoreStrings)
		if err != nil {
			slog.Warn(fmt.Sprintf("Warning: Invalid ignore-strings regex pattern '%s': %v", ignoreStrings, err))
		}
	}

	stringMapCapacity := 500
	constMapCapacity := 100

	if numbers {
		stringMapCapacity *= 2
	}

	path = InternString(path)
	ignore = InternString(ignore)
	ignoreStrings = InternString(ignoreStrings)

	fileSet := token.NewFileSet()

	return &Parser{
		path:                 path,
		ignore:               ignore,
		ignoreStrings:        ignoreStrings,
		ignoreTests:          ignoreTests,
		matchConstant:        matchConstant,
		findDuplicates:       findDuplicates,
		evalConstExpressions: evalConstExpressions,
		minLength:            minLength,
		minOccurrences:       minOccurrences,
		numberMin:            numberMin,
		numberMax:            numberMax,
		supportedTokens:      supportedTokens,
		supportedKinds:       supportedKinds,
		excludeTypes:         excludeTypes,
		maxConcurrency:       maxConcurrency,
		ignoreRegex:          ignoreRegex,
		ignoreStringsRegex:   ignoreStringsRegex,

		strs:        make(Strings, stringMapCapacity),
		consts:      make(Constants, constMapCapacity),
		stringCount: make(map[string]int, stringMapCapacity),

		batchSize:      50,
		enableBatching: true,

		fileSetCache: fileSet,
	}
}

// SetConcurrency sets how many files are parsed at once.
func (p *Parser) SetConcurrency(max int) {
	if max > 0 {
		p.maxConcurrency = max
	}
}

// EnableBatchProcessing parses the files in batches of batchSize.
func (p *Parser) EnableBatchProcessing(batchSize int) {
	p.enableBatching = true
	if batchSize > 0 {
		p.batchSize = batchSize
	}
}

// SetIgnoreFunctions skips the string literals passed to the named functions.
func (p *Parser) SetIgnoreFunctions(names []string) {
	if len(names) == 0 {
		p.ignoreFunctions = nil
		return
	}
	m := make(map[string]struct{}, len(names))
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name != "" {
			m[name] = struct{}{}
		}
	}
	p.ignoreFunctions = m
}

// SetIgnoreMapKeys controls whether the keys of map literals are skipped.
func (p *Parser) SetIgnoreMapKeys(ignore bool) {
	p.ignoreMapKeys = ignore
}

// ParseTree parses the tree and returns the strings and constants it found.
func (p *Parser) ParseTree() (Strings, Constants, error) {
	pathLen := len(p.path)

	if pathLen >= 5 && p.path[pathLen-3:] == "..." {
		return p.parseTreeConcurrent(p.path[:pathLen-3], true)
	} else {
		return p.parseTreeConcurrent(p.path, false)
	}
}

const (
	chanSize = 1000
)

func (p *Parser) parseTreeConcurrent(rootPath string, recursive bool) (Strings, Constants, error) {

	if p.enableBatching {
		return p.parseTreeBatched(rootPath, recursive)
	}

	fi, err := os.Stat(rootPath)
	if err == nil && !fi.IsDir() {
		fset := p.getFileSet()
		src, err := p.readFileEfficiently(rootPath)
		if err != nil {
			return nil, nil, err
		}

		f, err := parser.ParseFile(fset, rootPath, src, 0)
		if err != nil {
			return nil, nil, err
		}

		info := &types.Info{
			Types: make(map[ast.Expr]types.TypeAndValue),
			Defs:  make(map[*ast.Ident]types.Object),
		}

		chkConfig := &types.Config{
			Error: func(err error) {},
		}
		pkg := types.NewPackage("", f.Name.Name)
		_ = types.NewChecker(chkConfig, fset, pkg, info).Files([]*ast.File{f})

		ast.Walk(&treeVisitor{
			fileSet:     fset,
			packageName: f.Name.Name,
			p:           p,
			ignoreRegex: p.ignoreStringsRegex,
			typeInfo:    info,
		}, f)

		p.ProcessResults()
		return p.strs, p.consts, nil
	}

	filesChan := make(chan string, chanSize)

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(filesChan)

		if !recursive {
			entries, err := os.ReadDir(rootPath)
			if err != nil {
				slog.Error(fmt.Sprintf("Error reading directory %s: %v", rootPath, err))
				return
			}

			for _, entry := range entries {
				if entry.IsDir() {
					continue
				}

				path := filepath.Join(rootPath, entry.Name())
				if strings.HasSuffix(path, ".go") {

					if p.ignoreTests && strings.HasSuffix(path, testSuffix) {
						continue
					}

					if p.shouldSkipPath(path) {
						continue
					}

					filesChan <- path
				}
			}
			return
		}

		err := filepath.Walk(rootPath, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				slog.Error(fmt.Sprintf("Error accessing path %s: %v", path, err))
				return nil
			}

			if info.IsDir() {
				if p.shouldSkipPath(path) {
					return filepath.SkipDir
				}
				return nil
			}

			if strings.HasSuffix(path, ".go") {

				if p.ignoreTests && strings.HasSuffix(path, testSuffix) {
					return nil
				}

				if p.shouldSkipPath(path) {
					return nil
				}

				filesChan <- path
			}

			return nil
		})

		if err != nil {
			slog.Error(fmt.Sprintf("Error walking directory tree: %v", err))
		}
	}()

	fset, filesByPackage := p.parseConcurrently(filesChan)

	wg.Wait()

	info := &types.Info{
		Types: make(map[ast.Expr]types.TypeAndValue),
		Defs:  make(map[*ast.Ident]types.Object),
	}

	chkConfig := &types.Config{
		Error: func(err error) {},
	}

	for pkgName, files := range filesByPackage {
		chk := types.NewChecker(chkConfig, fset, types.NewPackage("", pkgName), info)
		_ = chk.Files(files)
	}

	p.visitConcurrently(fset, info, filesByPackage)

	p.ProcessResults()

	return p.strs, p.consts, nil
}

func (p *Parser) parseConcurrently(filesChan <-chan string) (*token.FileSet, map[string][]*ast.File) {

	var parserWg sync.WaitGroup

	fset := p.getFileSet()

	parsedFilesChan := make(chan parsedFile, chanSize)

	parserWg.Add(p.maxConcurrency)

	go func() {
		parserWg.Wait()
		close(parsedFilesChan)
	}()

	for i := 0; i < p.maxConcurrency; i++ {
		go func() {
			defer parserWg.Done()

			for filePath := range filesChan {

				src, err := p.readFileEfficiently(filePath)
				if err != nil {
					slog.Error(fmt.Sprintf("Error reading file %s: %v", filePath, err))
					continue
				}

				f, err := parser.ParseFile(fset, filePath, src, 0)
				if err != nil {
					slog.Error(fmt.Sprintf("Error parsing file %s: %v", filePath, err))
					continue
				}

				pkgName := f.Name.Name
				parsedFilesChan <- parsedFile{pkgName, f}
			}
		}()
	}

	fileCount := 0
	packageFiles := map[string][]*ast.File{}

	var readerWg sync.WaitGroup
	readerWg.Add(1)
	go func() {
		defer readerWg.Done()
		for parsed := range parsedFilesChan {
			packageFiles[parsed.pkgName] = append(packageFiles[parsed.pkgName], parsed.f)
			fileCount++
		}
	}()

	parserWg.Wait()

	readerWg.Wait()

	return fset, packageFiles
}

func (p *Parser) visitConcurrently(fset *token.FileSet, info *types.Info, filesByPackage map[string][]*ast.File) {
	var visitorWg sync.WaitGroup

	parsedFilesChan := make(chan parsedFile, chanSize)

	visitorWg.Add(p.maxConcurrency)

	for i := 0; i < p.maxConcurrency; i++ {
		go func() {
			defer visitorWg.Done()
			for pf := range parsedFilesChan {
				ast.Walk(&treeVisitor{
					fileSet:     fset,
					typeInfo:    info,
					packageName: pf.pkgName,
					p:           p,
					ignoreRegex: p.ignoreStringsRegex,
				}, pf.f)
			}
		}()
	}

	for pkgName, files := range filesByPackage {
		for _, f := range files {
			parsedFilesChan <- parsedFile{pkgName, f}
		}
	}
	close(parsedFilesChan)

	visitorWg.Wait()
}

func (p *Parser) parseTreeBatched(rootPath string, recursive bool) (Strings, Constants, error) {
	var (
		allFiles      []string
		allFilesByDir = make(map[string][]string)
	)

	if recursive {

		err := filepath.Walk(rootPath, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				slog.Error(fmt.Sprintf("Error accessing path %s: %v", path, err))
				return nil
			}

			if !info.IsDir() && strings.HasSuffix(path, ".go") {

				if p.ignoreTests && strings.HasSuffix(path, testSuffix) {
					return nil
				}

				if p.shouldSkipPath(path) {
					return nil
				}

				allFiles = append(allFiles, path)
				dir := filepath.Dir(path)
				allFilesByDir[dir] = append(allFilesByDir[dir], path)
			}

			return nil
		})

		if err != nil {
			return nil, nil, err
		}
	} else {

		entries, err := os.ReadDir(rootPath)
		if err != nil {
			return nil, nil, err
		}

		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}

			path := filepath.Join(rootPath, entry.Name())

			if strings.HasSuffix(path, ".go") {

				if p.ignoreTests && strings.HasSuffix(path, testSuffix) {
					continue
				}

				if p.shouldSkipPath(path) {
					continue
				}

				allFiles = append(allFiles, path)
				allFilesByDir[rootPath] = append(allFilesByDir[rootPath], path)
			}
		}
	}

	totalFiles := 0
	largeBatches := 0
	maxBatchSize := 0

	var batches [][]string
	var currBatch []string
	for _, pkgFiles := range allFilesByDir {
		size := len(currBatch)
		if size >= p.batchSize {
			batches = append(batches, currBatch)
			currBatch = nil
		}
		currBatch = append(currBatch, pkgFiles...)

		if size >= p.batchSize {
			largeBatches++
		}
		if size >= maxBatchSize {
			maxBatchSize = size
		}
		totalFiles += len(pkgFiles)
	}
	if len(currBatch) > 0 {
		batches = append(batches, currBatch)
	}

	slog.Info(fmt.Sprintf("Found %d Go files to process in batches of %d", totalFiles, p.batchSize))
	if largeBatches > 0 {
		slog.Warn(fmt.Sprintf("Warning: %d batches exceed the configured batch size. Largest batch contains %d files", largeBatches, maxBatchSize))
	}

	for i, batch := range batches {
		slog.Info(fmt.Sprintf("Processing batch %d/%d (%d files)", i+1, len(batches), len(batch)))

		fileChan := make(chan string, len(batch))
		for _, filePath := range batch {
			fileChan <- filePath
		}
		close(fileChan)

		fset, filesByPackage := p.parseConcurrently(fileChan)

		info := &types.Info{
			Types: make(map[ast.Expr]types.TypeAndValue),
			Defs:  make(map[*ast.Ident]types.Object),
		}

		chkConfig := &types.Config{
			Error: func(err error) {},
		}
		for pkgName, files := range filesByPackage {
			chk := types.NewChecker(chkConfig, fset, types.NewPackage("", pkgName), info)
			_ = chk.Files(files)
		}

		p.visitConcurrently(fset, info, filesByPackage)

		if totalFiles > 10000 && len(batch) >= 1000 {
			runtime.GC()
		}
	}

	p.ProcessResults()

	return p.strs, p.consts, nil
}

func (p *Parser) readFileEfficiently(path string) ([]byte, error) {

	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() {
		if closeErr := f.Close(); closeErr != nil {
			slog.Error(fmt.Sprintf("Error closing file: %v", closeErr))
		}
	}()

	info, err := f.Stat()
	if err != nil {
		return nil, err
	}

	if info.Size() < 8192 {
		return io.ReadAll(f)
	}

	size := info.Size()
	buf := make([]byte, size)

	n, err := io.ReadFull(f, buf)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return nil, err
	}

	return buf[:n], nil
}

func (p *Parser) getFileSet() *token.FileSet {
	p.fileSetMutex.Lock()
	defer p.fileSetMutex.Unlock()

	if p.fileSetCache != nil {
		return p.fileSetCache
	}

	p.fileSetCache = token.NewFileSet()
	return p.fileSetCache
}

func (p *Parser) shouldSkipPath(path string) bool {
	if p.ignoreRegex != nil {
		if p.ignoreRegex.MatchString(path) {
			return true
		}
	} else if len(p.ignore) != 0 {

		match, err := regexp.MatchString(p.ignore, path)
		if err != nil {
			slog.Error(fmt.Sprintf("Error matching ignore pattern on %s: %v", path, err))
			return false
		}
		if match {
			return true
		}
	}
	return false
}

// IncrementStringCount counts one more occurrence of str and returns the new count.
func (p *Parser) IncrementStringCount(str string) int {
	p.stringCountMutex.Lock()
	defer p.stringCountMutex.Unlock()

	p.stringCount[str]++
	return p.stringCount[str]
}

// GetStringCount returns how many times str occurred.
func (p *Parser) GetStringCount(str string) int {
	p.stringCountMutex.RLock()
	defer p.stringCountMutex.RUnlock()

	return p.stringCount[str]
}

// ProcessResults filters the collected strings and constants by the configured thresholds.
func (p *Parser) ProcessResults() {
	p.stringMutex.Lock()
	defer p.stringMutex.Unlock()

	p.stringCountMutex.Lock()
	defer p.stringCountMutex.Unlock()

	for str := range p.strs {

		count := p.stringCount[str]
		if count < p.minOccurrences {
			delete(p.strs, str)
			delete(p.stringCount, str)
			continue
		}

		if p.ignoreStrings != "" {
			if p.ignoreStringsRegex != nil {

				if p.ignoreStringsRegex.MatchString(str) {
					delete(p.strs, str)
					delete(p.stringCount, str)
					continue
				}
			} else {

				match, err := regexp.MatchString(p.ignoreStrings, str)
				if err != nil {
					slog.Error(err.Error())
				}
				if match {
					delete(p.strs, str)
					delete(p.stringCount, str)
					continue
				}
			}
		}

		if i, err := strconv.ParseInt(str, 0, 0); err == nil {
			if (p.numberMin != 0 && i < int64(p.numberMin)) ||
				(p.numberMax != 0 && i > int64(p.numberMax)) {
				delete(p.strs, str)
				delete(p.stringCount, str)
			}
		}
	}
}

type parsedFile struct {
	pkgName string
	f       *ast.File
}

// Strings maps each repeated string to the positions where it occurs.
type Strings map[string][]ExtendedPos

// Constants maps each constant value to the constants that declare it.
type Constants map[string][]ConstType

// ConstType is one declared constant with its package and value.
type ConstType struct {
	token.Position

	Name        string
	packageName string
	valueKey    string
}

// ValueKey returns the key that identifies the constant value.
func (c ConstType) ValueKey() string {
	return c.valueKey
}

// ExtendedPos is a source position with the package it occurs in.
type ExtendedPos struct {
	token.Position

	packageName string
}

// Type is the kind of expression a string literal occurs in.
type Type int

const (
	// Assignment is a string literal on the right of an assignment.
	Assignment Type = iota

	// Binary is a string literal operand of a binary expression.
	Binary

	// Case is a string literal in a case clause.
	Case

	// Return is a string literal in a return statement.
	Return

	// Call is a string literal passed to a function call.
	Call

	// CompositeLit is a string literal in a composite literal.
	CompositeLit
)
