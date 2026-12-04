// Package hostedcase holds the txtar identity-case helpers shared by the hosted-linter test packages.
package hostedcase

import (
	"regexp"
	"sort"
	"strings"
)

var marker = regexp.MustCompile(`(?m)^-- (.+) --\n`)

// SplitCase splits a txtar identity case into its files, the expected output and the exit code.
func SplitCase(src string) (files map[string]string, expected string, exit string) {
	files = map[string]string{}
	idx := marker.FindAllStringSubmatchIndex(src, -1)
	for i, m := range idx {
		end := len(src)
		if i+1 < len(idx) {
			end = idx[i+1][0]
		}
		name, body := src[m[2]:m[3]], src[m[1]:end]
		switch name {
		case "expected":
			expected = body
		case "exit":
			exit = strings.TrimSpace(body)
		default:
			files[name] = body
		}
	}
	return files, expected, exit
}

// Normalise sorts the finding lines of a vxlint run and tags each with its linter.
func Normalise(out, linter string) string {
	var lines []string
	for _, l := range strings.Split(out, "\n") {
		if l == "" || strings.HasPrefix(l, "files=") || strings.HasPrefix(l, "typed:") {
			continue
		}
		lines = append(lines, l+" ("+linter+")")
	}
	sort.Slice(lines, func(i, j int) bool { return lines[i] < lines[j] })
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n") + "\n"
}

// DiffLines renders the lines that differ between want and got as a -/+ listing.
func DiffLines(want, got string) string {
	w, g := map[string]bool{}, map[string]bool{}
	for _, l := range strings.Split(want, "\n") {
		w[l] = true
	}
	var b strings.Builder
	for _, l := range strings.Split(got, "\n") {
		g[l] = true
		if l != "" && !w[l] {
			b.WriteString("+ " + l + "\n")
		}
	}
	for _, l := range strings.Split(want, "\n") {
		if l != "" && !g[l] {
			b.WriteString("- " + l + "\n")
		}
	}
	return b.String()
}
