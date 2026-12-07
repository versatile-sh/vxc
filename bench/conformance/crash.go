package conformance

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	crashLine     = regexp.MustCompile(`(?m)(?:^|: )((?:formatter )?panic: .*|fatal error: .*|goroutine \d+ \[.*|.*export data is newer version.*)$`)
	internalError = regexp.MustCompile(`(?m)^.*(?:gcimporter: |internal error).*$`)
)

// Crash is the first panic, formatter panic, fatal error, goroutine dump or newer-export-data line in out, as printed or Go-quoted,
// then at exit 2 the first recovered internal error, then at exit < 0 "killed by a signal"; "" when there is none.
func Crash(out string, exit int) string {
	texts := append([]string{out}, quotedTexts(out)...)
	for _, t := range texts {
		if m := crashLine.FindStringSubmatch(t); m != nil {
			return strings.TrimRight(m[1], "\r")
		}
	}
	if exit == 2 {
		for _, t := range texts {
			if m := internalError.FindString(t); m != "" {
				return strings.TrimRight(m, "\r")
			}
		}
	}
	if exit < 0 {
		return "killed by a signal"
	}
	return ""
}

func quotedTexts(out string) []string {
	var texts []string
	for i := range len(out) {
		if out[i] != '"' {
			continue
		}
		q, err := strconv.QuotedPrefix(out[i:])
		if err != nil {
			continue
		}
		if u, err := strconv.Unquote(q); err == nil && strings.ContainsAny(u, "\n:") {
			texts = append(texts, u)
		}
	}
	return texts
}
