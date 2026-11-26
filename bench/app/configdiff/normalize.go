package configdiff

import (
	"fmt"
	"path/filepath"
	"strings"
)

const unusedNolint = "unused nolint directive"

// Issue is one finding in comparable form: Key is file, line and message; Linter is the tool's own name.
type Issue struct {
	Key    string `json:"key"`
	Linter string `json:"linter"`
}

// Normalize turns a finding into "relative/path.go:line: message" under root, collapsing message whitespace.
// Unused nolint directives of golangci nolintlint and vxlint nolint-unused share one message, so they match.
func Normalize(root, file string, line int, message string, linter string) Issue {
	if linter == "nolintlint" || linter == "nolint-unused" {
		message = unusedNolint
	}
	rel := file
	if filepath.IsAbs(file) {
		if r, err := filepath.Rel(root, file); err == nil {
			rel = r
		}
	}
	return Issue{Key: fmt.Sprintf("%s:%d: %s", filepath.ToSlash(rel), line, strings.Join(strings.Fields(message), " ")), Linter: linter}
}

// Diff returns the issues only left has and only right has, matching duplicates by count.
func Diff(left, right []Issue) (onlyLeft, onlyRight []Issue) {
	inRight := counts(right)
	for _, l := range left {
		if inRight[l.Key] > 0 {
			inRight[l.Key]--
			continue
		}
		onlyLeft = append(onlyLeft, l)
	}
	inLeft := counts(left)
	for _, r := range right {
		if inLeft[r.Key] > 0 {
			inLeft[r.Key]--
			continue
		}
		onlyRight = append(onlyRight, r)
	}
	return onlyLeft, onlyRight
}

func counts(issues []Issue) map[string]int {
	m := make(map[string]int, len(issues))
	for _, i := range issues {
		m[i.Key]++
	}
	return m
}
