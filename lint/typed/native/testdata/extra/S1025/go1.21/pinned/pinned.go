package pinned

import (
	f "fmt"
	"strings"
)

type fmtShadow struct{}

func (fmtShadow) Sprintf(string, ...any) string { return "" }

func parenthesised(s string, t strings.Builder) []string {
	return []string{
		(f.Sprintf)("%s", s),
		f.Sprintf(("%s"), (s)),
		(f.Sprintf)(("%s"), (s)),
		f.Sprintf("%s", &t),
		f.Sprintf("%s", t.String()),
	}
}

func shadowed(s string) string {
	fmt := fmtShadow{}
	return fmt.Sprintf("%s", s)
}

func notTwo(s string) []string {
	return []string{
		f.Sprintf("%s", s, s),
		f.Sprintf("%s"),
	}
}
