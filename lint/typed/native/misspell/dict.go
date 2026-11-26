package misspell

import (
	_ "embed"
	"strings"
)

var (
	//go:embed main.txt
	mainWords string
	//go:embed american.txt
	americanWords string
	//go:embed british.txt
	britishWords string
)

func pairs(list string) []string {
	out := make([]string, 0, 2*strings.Count(list, "\n"))
	for line := range strings.Lines(list) {
		typo, correction, _ := strings.Cut(strings.TrimSuffix(line, "\n"), "\t")
		out = append(out, typo, correction)
	}
	return out
}
