// Package pattern matches type and field paths against regular expressions that must span the whole path.
package pattern

import (
	"errors"
	"fmt"
	"regexp"
)

// List is a set of compiled patterns.
type List []*regexp.Regexp

// NewList compiles patterns, refusing an empty or invalid one.
func NewList(patterns ...string) (List, error) {
	if len(patterns) == 0 {
		return nil, nil
	}

	list := make(List, 0, len(patterns))

	for _, pattern := range patterns {
		re, err := compilePattern(pattern)
		if err != nil {
			return nil, err
		}

		list = append(list, re)
	}

	return list, nil
}

// MatchFullString reports whether a pattern matches the whole of target.
func (l List) MatchFullString(target string) bool {
	for i := range len(l) {
		if matchesFull(l[i], target) {
			return true
		}
	}

	return false
}

// MatchFullStringExcept reports whether a pattern matches the whole of target and not the whole of excepted.
func (l List) MatchFullStringExcept(target, excepted string) bool {
	for i := range len(l) {
		if matchesFull(l[i], target) && !matchesFull(l[i], excepted) {
			return true
		}
	}

	return false
}

func matchesFull(re *regexp.Regexp, target string) bool {
	loc := re.FindStringIndex(target)

	return loc != nil && loc[0] == 0 && loc[1] == len(target)
}

func compilePattern(pattern string) (*regexp.Regexp, error) {
	if pattern == "" {
		return nil, errors.New("empty regular expression is not allowed")
	}

	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("compile regular expression (pattern=%s): %w", pattern, err)
	}

	re.Longest()

	return re, nil
}
