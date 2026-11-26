package host_test

import (
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/lint/host"
)

func TestGodot(t *testing.T) {
	cases := []struct {
		pkg      string
		settings map[string]any
		want     []string
	}{
		{"godotdefault", map[string]any{}, []string{"a.go:4: Comment should end in a period"}},
		{"godotset", map[string]any{"scope": "toplevel", "exclude": []any{"^todo:"}, "period": false, "capital": true},
			[]string{"a.go:10: Sentence should start with a capital letter"}},
		{"godotdefault", map[string]any{"scope": "nosuch"}, nil},
		{"godotset", map[string]any{"scope": "toplevel", "capital": true},
			[]string{"a.go:10: Comment should end in a period", "a.go:10: Sentence should start with a capital letter"}},
	}
	i := slices.IndexFunc(host.Linters, func(l host.Linter) bool { return l.Name == "godot" })
	for _, c := range cases {
		a, err := host.Linters[i].Configure(c.settings)
		if err != nil {
			t.Fatal(err)
		}
		if got := diagnosticsOf(t, a, c.pkg); !slices.Equal(got, c.want) {
			t.Errorf("%s %v: got %q, want %q", c.pkg, c.settings, got, c.want)
		}
	}
	if err := configureHosted("godot", map[string]any{"exclude": []any{"("}}); err == nil {
		t.Fatal("an invalid exclude pattern was accepted")
	}
}
