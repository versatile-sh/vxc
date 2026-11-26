package host_test

import (
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/lint/host"
)

func TestMisspellExtraWordErrorsAreGolangciLints(t *testing.T) {
	cases := []struct{ typo, correction, want string }{
		{"", "x", `process extra words: typo ("") and correction ("x") fields should not be empty`},
		{"abc", "", `process extra words: typo ("abc") and correction ("") fields should not be empty`},
		{"ab1c", "abc", `process extra words: the word "ab1c" in the 'typo' field should only contain letters`},
		{"abc", "ab-c", `process extra words: the word "ab-c" in the 'correction' field should only contain letters`},
		{"  ", "x", `process extra words: the word "  " in the 'typo' field should only contain letters`},
		{"abc", "ab c", `process extra words: the word "ab c" in the 'correction' field should only contain letters`},
	}
	i := slices.IndexFunc(host.Linters, func(l host.Linter) bool { return l.Name == "misspell" })
	for _, c := range cases {
		_, err := host.Linters[i].Configure(map[string]any{"extra-words": []any{map[string]any{"typo": c.typo, "correction": c.correction}}})
		if err == nil || err.Error() != "misspell settings: "+c.want {
			t.Errorf("typo %q correction %q: got %v, want %s", c.typo, c.correction, err, c.want)
		}
	}
}
