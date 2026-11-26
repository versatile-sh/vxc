package goconst

import (
	"go/ast"
	"go/token"
	"go/types"
	"sort"
	"strings"
	"sync"
)

// Issue is one repeated string or constant that goconst reports, with where it occurs and what it duplicates.
type Issue struct {
	Pos              token.Position
	OccurrencesCount int
	Str              string
	MatchingConst    string
	DuplicateConst   string
	DuplicatePos     token.Position
}

// Config holds the goconst settings that decide which strings and constants are reported.
type Config struct {
	IgnoreStrings []string

	IgnoreTests bool

	MatchWithConstants bool

	MinStringLength int

	MinOccurrences int

	ParseNumbers bool

	NumberMin int

	NumberMax int

	ExcludeTypes map[Type]bool

	FindDuplicates bool

	EvalConstExpressions bool

	IgnoreFunctions []string

	IgnoreMapKeys bool
}

// NewWithIgnorePatterns builds a Parser for the path with the ignore patterns applied.
func NewWithIgnorePatterns(
	path, ignore string,
	ignoreStrings []string,
	ignoreTests, matchConstant, numbers, findDuplicates, evalConstExpressions bool,
	numberMin, numberMax, minLength, minOccurrences int,
	excludeTypes map[Type]bool) *Parser {

	var ignoreStringsPattern string
	if len(ignoreStrings) > 0 {
		if len(ignoreStrings) > 1 {

			patterns := make([]string, len(ignoreStrings))
			for i, pattern := range ignoreStrings {
				patterns[i] = "(" + pattern + ")"
			}
			ignoreStringsPattern = strings.Join(patterns, "|")
		} else {

			ignoreStringsPattern = ignoreStrings[0]
		}
	}

	return New(
		path,
		ignore,
		ignoreStringsPattern,
		ignoreTests,
		matchConstant,
		numbers,
		findDuplicates,
		evalConstExpressions,
		numberMin,
		numberMax,
		minLength,
		minOccurrences,
		excludeTypes,
	)
}

// RunWithConfig reports the repeated strings and duplicate constants of files under cfg.
func RunWithConfig(files []*ast.File, fset *token.FileSet, typeInfo *types.Info, cfg *Config) ([]Issue, error) {
	p := NewWithIgnorePatterns(
		"",
		"",
		cfg.IgnoreStrings,
		cfg.IgnoreTests,
		cfg.MatchWithConstants,
		cfg.ParseNumbers,
		cfg.FindDuplicates,
		cfg.EvalConstExpressions,
		cfg.NumberMin,
		cfg.NumberMax,
		cfg.MinStringLength,
		cfg.MinOccurrences,
		cfg.ExcludeTypes,
	)

	if len(cfg.IgnoreFunctions) > 0 {
		p.SetIgnoreFunctions(cfg.IgnoreFunctions)
	}

	if cfg.IgnoreMapKeys {
		p.SetIgnoreMapKeys(true)
	}

	expectedIssues := len(files) * 5
	if expectedIssues > 1000 {
		expectedIssues = 1000
	}

	issueBuffer := make([]Issue, 0, expectedIssues)

	var wg sync.WaitGroup
	sem := make(chan struct{}, p.maxConcurrency)

	filteredFiles := make([]*ast.File, 0, len(files))

	for _, f := range files {
		if p.ignoreTests {
			if filename := fset.Position(f.Pos()).Filename; strings.HasSuffix(filename, "_test.go") {
				continue
			}
		}
		filteredFiles = append(filteredFiles, f)
	}

	for _, f := range filteredFiles {
		wg.Add(1)
		sem <- struct{}{}

		go func(f *ast.File) {
			defer func() {
				<-sem
				wg.Done()
			}()

			pkgName := ""
			if f.Name != nil {
				pkgName = f.Name.Name
			}

			ast.Walk(&treeVisitor{
				fileSet:     fset,
				packageName: InternString(pkgName),
				p:           p,
				ignoreRegex: p.ignoreStringsRegex,
				typeInfo:    typeInfo,
			}, f)
		}(f)
	}

	wg.Wait()

	p.ProcessResults()

	p.stringMutex.RLock()
	p.stringCountMutex.RLock()

	stringKeys := make([]string, 0, len(p.strs))

	for str := range p.strs {
		if count := p.stringCount[str]; count >= p.minOccurrences {
			stringKeys = append(stringKeys, str)
		}
	}

	sort.Strings(stringKeys)

	for _, str := range stringKeys {

		positions := append([]ExtendedPos(nil), p.strs[str]...)
		if len(positions) == 0 {
			continue
		}

		sortPositions(positions)

		var nonTestCount, testCount int
		for _, pos := range positions {
			if strings.HasSuffix(pos.Filename, testSuffix) {
				testCount++
			} else {
				nonTestCount++
			}
		}

		var anyMatchingConst, nonTestMatchingConst string
		if p.matchConstant {
			p.constMutex.RLock()
			raw := p.consts[str]
			p.constMutex.RUnlock()

			if len(raw) > 0 {

				csts := append([]ConstType(nil), raw...)
				sortConstants(csts)
				anyMatchingConst = csts[0].Name
				for _, cst := range csts {
					if !strings.HasSuffix(cst.Filename, testSuffix) {
						nonTestMatchingConst = cst.Name
						break
					}
				}
			}
		}

		seen := make(map[string]bool)
		for _, pos := range positions {
			if seen[pos.Filename] {
				continue
			}
			seen[pos.Filename] = true

			isTest := strings.HasSuffix(pos.Filename, testSuffix)

			scopeCount := nonTestCount
			if isTest {
				scopeCount = testCount
			}

			if scopeCount < p.minOccurrences {
				continue
			}

			matchingConst := nonTestMatchingConst
			if isTest && matchingConst == "" {
				matchingConst = anyMatchingConst
			}

			issueBuffer = append(issueBuffer, Issue{
				Pos:              pos.Position,
				OccurrencesCount: scopeCount,
				Str:              str,
				MatchingConst:    matchingConst,
			})
		}
	}

	p.stringCountMutex.RUnlock()
	p.stringMutex.RUnlock()

	if p.findDuplicates {
		p.constMutex.RLock()

		for _, group := range duplicateConstGroups(p.consts) {
			allConsts := group.consts

			var nonTestConsts, testConsts []ConstType
			for _, cst := range allConsts {
				if strings.HasSuffix(cst.Filename, testSuffix) {
					testConsts = append(testConsts, cst)
				} else {
					nonTestConsts = append(nonTestConsts, cst)
				}
			}

			for _, scopeConsts := range [][]ConstType{nonTestConsts, testConsts} {
				sortConstants(scopeConsts)
				for i := 1; i < len(scopeConsts); i++ {
					issueBuffer = append(issueBuffer, Issue{
						Pos:            scopeConsts[i].Position,
						Str:            group.displayValue,
						DuplicateConst: scopeConsts[0].Name,
						DuplicatePos:   scopeConsts[0].Position,
					})
				}
			}
		}

		p.constMutex.RUnlock()
	}

	return issueBuffer, nil
}

// Run reports the repeated strings and duplicate constants of files with the default settings.
func Run(files []*ast.File, fset *token.FileSet, typeInfo *types.Info, cfg *Config) ([]Issue, error) {
	return RunWithConfig(files, fset, typeInfo, cfg)
}

func lessPosition(a, b token.Position) bool {
	if a.Filename != b.Filename {
		return a.Filename < b.Filename
	}
	if a.Line != b.Line {
		return a.Line < b.Line
	}
	return a.Column < b.Column
}

func sortPositions(positions []ExtendedPos) {
	sort.Slice(positions, func(i, j int) bool {
		return lessPosition(positions[i].Position, positions[j].Position)
	})
}

func sortConstants(consts []ConstType) {
	sort.Slice(consts, func(i, j int) bool {
		return lessPosition(consts[i].Position, consts[j].Position)
	})
}

type duplicateConstGroup struct {
	displayValue string
	consts       []ConstType
}

func duplicateConstGroups(consts Constants) []duplicateConstGroup {
	groups := make(map[string]duplicateConstGroup, len(consts))
	for displayValue, values := range consts {
		for _, cst := range values {
			key := cst.ValueKey()
			if key == "" {
				key = displayValue
			}

			group := groups[key]
			if group.displayValue == "" || displayValue < group.displayValue {
				group.displayValue = displayValue
			}
			group.consts = append(group.consts, cst)
			groups[key] = group
		}
	}

	keys := make([]string, 0, len(groups))
	for key, group := range groups {
		if len(group.consts) > 1 {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)

	result := make([]duplicateConstGroup, 0, len(keys))
	for _, key := range keys {
		result = append(result, groups[key])
	}
	return result
}
