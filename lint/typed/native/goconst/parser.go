package goconst

import (
	"go/constant"
	"go/token"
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

const (
	testSuffix = "_test.go"
)

// Parser collects the string literals and constants of the files it visits.
type Parser struct {
	ignoreTests, matchConstant bool
	findDuplicates             bool
	minLength, minOccurrences  int
	numberMin, numberMax       int
	excludeTypes               map[Type]bool
	ignoreFunctions            map[string]struct{}
	ignoreMapKeys              bool
	maxConcurrency             int
	evalConstExpressions       bool
	ignoreStringsRegex         *regexp.Regexp

	supportedTokens []token.Token
	supportedKinds  []constant.Kind

	strs        Strings
	consts      Constants
	stringMutex sync.RWMutex
	constMutex  sync.RWMutex

	stringCount      map[string]int
	stringCountMutex sync.RWMutex
}

func newParser(cfg *Config) *Parser {
	supportedTokens := []token.Token{token.STRING}
	supportedKinds := []constant.Kind{constant.String}
	stringMapCapacity := 500
	if cfg.ParseNumbers {
		supportedTokens = append(supportedTokens, token.INT, token.FLOAT)
		supportedKinds = append(supportedKinds, constant.Complex, constant.Float, constant.Int)
		stringMapCapacity *= 2
	}

	return &Parser{
		ignoreTests:          cfg.IgnoreTests,
		matchConstant:        cfg.MatchWithConstants,
		findDuplicates:       cfg.FindDuplicates,
		evalConstExpressions: cfg.EvalConstExpressions,
		minLength:            cfg.MinStringLength,
		minOccurrences:       cfg.MinOccurrences,
		numberMin:            cfg.NumberMin,
		numberMax:            cfg.NumberMax,
		supportedTokens:      supportedTokens,
		supportedKinds:       supportedKinds,
		excludeTypes:         cfg.ExcludeTypes,
		maxConcurrency:       runtime.NumCPU(),
		ignoreStringsRegex:   cfg.IgnoreRegex,

		strs:        make(Strings, stringMapCapacity),
		consts:      make(Constants, 100),
		stringCount: make(map[string]int, stringMapCapacity),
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

// IncrementStringCount counts one more occurrence of str and returns the new count.
func (p *Parser) IncrementStringCount(str string) int {
	p.stringCountMutex.Lock()
	defer p.stringCountMutex.Unlock()

	p.stringCount[str]++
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

		if p.ignoreStringsRegex != nil && p.ignoreStringsRegex.MatchString(str) {
			delete(p.strs, str)
			delete(p.stringCount, str)
			continue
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
