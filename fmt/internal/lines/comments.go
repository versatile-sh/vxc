package lines

import (
	"regexp"
	"strings"
	"sync"
)

var directive = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`\s*//(line |extern |export |[a-z0-9]+:[a-z0-9])`) })

type wrapper struct {
	cfg    Config
	out    []string
	words  []string
	prefix string
}

func shortenComments(content []byte, cfg Config) []byte {
	if len(content) == 0 {
		return content
	}
	w := &wrapper{cfg: cfg}
	for _, line := range strings.Split(string(content), "\n") {
		if isComment(line) && !isMarker(line) && !directive().MatchString(line) && lineLength(line, cfg.TabLen) > cfg.MaxLen {
			start := strings.Index(line, "//")
			w.prefix = line[:start+2]
			w.words = append(w.words, strings.Split(strings.Trim(line[start+2:], " "), " ")...)
			continue
		}
		w.flush()
		w.out = append(w.out, line)
	}
	return []byte(strings.Join(w.out, "\n"))
}

func (w *wrapper) flush() {
	limit := w.cfg.MaxLen - lineLength(w.prefix, w.cfg.TabLen)
	var cur []string
	n := 0
	for _, word := range w.words {
		if n > 0 && n+1+len(word) > limit {
			w.out = append(w.out, w.prefix+" "+strings.Join(cur, " "))
			cur, n = nil, 0
		}
		cur = append(cur, word)
		n += 1 + len(word)
	}
	if n > 0 {
		w.out = append(w.out, w.prefix+" "+strings.Join(cur, " "))
	}
	w.words = nil
}
