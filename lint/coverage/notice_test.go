package coverage_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var nativeEntryStart = regexp.MustCompile(`^lint/typed/native/([^/\s]+)/(?:LICENSE)? is `)

func noticeEntries(text string) []string {
	var entries []string
	var current []string
	flush := func() {
		if len(current) > 0 {
			entries = append(entries, strings.Join(current, "\n"))
			current = nil
		}
	}
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) == "" || nativeEntryStart.MatchString(line) {
			flush()
		}
		if strings.TrimSpace(line) != "" {
			current = append(current, line)
		}
	}
	flush()
	return entries
}

func TestNoticeHasNoDuplicateEntries(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "NOTICE"))
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	started := map[string]bool{}
	for _, entry := range noticeEntries(string(data)) {
		if strings.HasPrefix(entry, "    ") {
			continue
		}
		if seen[entry] {
			t.Errorf("NOTICE holds this paragraph twice: %.80q", entry)
		}
		seen[entry] = true
		first, _, _ := strings.Cut(entry, "\n")
		if m := nativeEntryStart.FindStringSubmatch(first); m != nil {
			if started[m[1]] {
				t.Errorf("NOTICE holds two entries starting with lint/typed/native/%s/", m[1])
			}
			started[m[1]] = true
		}
	}
}
