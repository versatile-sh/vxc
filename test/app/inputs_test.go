package app

import (
	"slices"
	"testing"
)

func TestLiteralPaths(t *testing.T) {
	src := "f, _ := os.Open(\"testdata/x.json\")\nb, _ := os.ReadFile(filepath.Join(\"..\", \"docs\", \"a.md\"))\nos.ReadFile(name)\nos.Stat(`/abs`)\nopts := godog.Options{Format: \"pretty\", Paths: []string{\"../features\", \"local.feature\"}, TestingT: t}\n"
	got := literalPaths(src)
	if want := []string{"testdata/x.json", "../features", "local.feature", "../docs/a.md"}; !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestRequireOnly(t *testing.T) {
	base := "module m\n\ngo 1.22\n\nrequire (\n\ta v1.0.0\n\tb v1.0.0\n)\n"
	cases := []struct {
		name, after string
		want        []string
		ok          bool
	}{
		{"one bump", "module m\n\ngo 1.22\n\nrequire (\n\ta v1.1.0\n\tb v1.0.0\n)\n", []string{"a"}, true},
		{"added and removed", "module m\n\ngo 1.22\n\nrequire (\n\tb v1.0.0\n\tc v1.0.0\n)\n", []string{"c", "a"}, true},
		{"go directive", "module m\n\ngo 1.23\n\nrequire (\n\ta v1.0.0\n\tb v1.0.0\n)\n", nil, false},
		{"replace added", base + "\nreplace a => ./a\n", nil, false},
		{"toolchain added", "module m\n\ngo 1.22\n\ntoolchain go1.27.3\n\nrequire (\n\ta v1.0.0\n\tb v1.0.0\n)\n", nil, false},
	}
	for _, tc := range cases {
		got, ok := requireOnly([]byte(base), []byte(tc.after))
		if ok != tc.ok || !slices.Equal(got, tc.want) {
			t.Errorf("%s: got %q %v, want %q %v", tc.name, got, ok, tc.want, tc.ok)
		}
	}
	if _, ok := requireOnly([]byte("module m\n\ngo 1.16\n\nrequire a v1.0.0\n"), []byte("module m\n\ngo 1.16\n\nrequire a v1.1.0\n")); ok {
		t.Error("an unpruned module graph (go < 1.17) must not be a pure bump")
	}
}
