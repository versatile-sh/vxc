package slogstyle

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

var specEntry = regexp.MustCompile("(?:``\\s(.*?)\\s``|`([^`]*)`) ([A-Z-]+|none)(?:;|$)")

func specTable(t *testing.T, heading string, lines, entries int) map[string]string {
	t.Helper()
	raw, err := os.ReadFile("SPEC.md")
	if err != nil {
		t.Fatal(err)
	}
	spec := string(raw)
	i := strings.Index(spec, heading)
	if i < 0 {
		t.Fatalf("SPEC.md has no %q", heading)
	}
	out := map[string]string{}
	var rows []string
	for _, l := range strings.Split(spec[i:], "\n") {
		if strings.HasPrefix(l, "`") {
			rows = append(rows, l)
		}
		if len(rows) == lines {
			break
		}
	}
	unescape := strings.NewReplacer(`\t`, "\t", `\n`, "\n", `\"`, `"`)
	for _, row := range rows {
		for _, m := range specEntry.FindAllStringSubmatch(row, -1) {
			out[unescape.Replace(m[1]+m[2])] = m[3]
		}
	}
	if len(out) != entries {
		t.Fatalf("read %d entries under %q, want %d", len(out), heading, entries)
	}
	return out
}

func TestKeyNamingMatchesTheSpecTables(t *testing.T) {
	letters := map[string]string{"snake": "S", "kebab": "K", "camel": "C", "pascal": "P"}
	for key, want := range specTable(t, "### `key-naming-case`", 4, 201) {
		for kind, l := range letters {
			if reported := !inCase(key, kind); reported != strings.Contains(want, l) {
				t.Errorf("%q under %s: reported %v, spec says %q", key, kind, reported, want)
			}
		}
	}
}

func TestMessageStyleMatchesTheSpecProbes(t *testing.T) {
	for msg, want := range specTable(t, "Observed outcomes", 2, 103) {
		for style, l := range map[string]string{"lowercased": "L", "capitalized": "C"} {
			if got := styleReport(msg, style); got != strings.Contains(want, l) {
				t.Errorf("%q under %s: reported %v, spec says %q", msg, style, got, want)
			}
		}
	}
}
