package m

import (
	"io"
	"strconv"
)

func rows(w io.Writer, ns []int) []string {
	out := make([]string, 0, len(ns))
	for _, n := range ns {
		_, _ = io.WriteString(w, "---\n")
		out = append(out, "header", strconv.Itoa(n))
	}
	return out
}
