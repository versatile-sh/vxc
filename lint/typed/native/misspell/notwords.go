// This file is notwords.go and url.go of github.com/golangci/misspell v0.8.0 (MIT), see NOTICE: the redaction of the
// text that is not prose, run on the flagged lines only.

package misspell

import (
	"bytes"
	"regexp"
	"strings"
	"sync"
	"unicode"
)

var (
	reEmail = sync.OnceValue(func() *regexp.Regexp {
		return regexp.MustCompile(`[[:alnum:]_.%+-]+@[[:alnum:]-.]+\.[[:alpha:]]{2,6}[^[:alpha:]]`)
	})
	reBackslash = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`\\[[:lower:]]`) })

	reHost = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`([[:alnum:]-]+\.)+[[:alpha:]]{2,63}`) })
)

func removePath(s string) string {
	out := bytes.Buffer{}

	var idx int
	for s != "" {
		if idx = strings.IndexByte(s, '/'); idx == -1 {
			out.WriteString(s)
			break
		}

		if idx > 0 {
			idx--
		}

		var chclass string

		switch s[idx] {
		case '/', ' ', '\n', '\t', '\r':
			chclass = " \n\r\t"
		case '[':
			chclass = "]\n"
		case '(':
			chclass = ")\n"
		default:
			out.WriteString(s[:idx+2])
			s = s[idx+2:]

			continue
		}

		endx := strings.IndexAny(s[idx+1:], chclass)
		if endx != -1 {
			out.WriteString(s[:idx+1])
			out.Write(bytes.Repeat([]byte{' '}, endx))
			s = s[idx+endx+1:]
		} else {
			out.WriteString(s)
			break
		}
	}

	return out.String()
}

func replaceWithBlanks(s string) string {
	return strings.Repeat(" ", len(s))
}

func replaceHost(s string) string {
	for _, r := range s {
		if unicode.IsUpper(r) {
			return s
		}
	}

	return replaceWithBlanks(s)
}

func removeEmail(s string) string {
	return reEmail().ReplaceAllStringFunc(s, replaceWithBlanks)
}

func removeHost(s string) string {
	return reHost().ReplaceAllStringFunc(s, replaceHost)
}

func removeBackslashEscapes(s string) string {
	return reBackslash().ReplaceAllStringFunc(s, replaceWithBlanks)
}

func removeNotWords(s string) string {

	return removeBackslashEscapes(removeHost(removeEmail(removePath(stripURL(s)))))
}

var reURL = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`(?i)(https?|ftp)://(-\.)?([^\s/?.#]+\.?)+(/\S*)?`) })

func stripURL(s string) string {
	return reURL().ReplaceAllStringFunc(s, replaceWithBlanks)
}
