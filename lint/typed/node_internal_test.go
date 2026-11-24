package typed

import "testing"

func TestACgoFindingNamesTheSourceInThePackageDirectory(t *testing.T) {
	n := &node{pkg: &Package{Dir: "/work/m", CgoFiles: []string{"c.go"}, GoFiles: []string{"a.go"}}}
	for name, want := range map[string]string{
		"/other/m/c.go":       "/work/m/c.go",
		"/work/m/c.go":        "/work/m/c.go",
		"/other/m/a.go":       "/other/m/a.go",
		"/cache/go-build/x-d": "/cache/go-build/x-d",
	} {
		if got := n.sourcePath(name); got != want {
			t.Errorf("sourcePath(%q) = %q, want %q", name, got, want)
		}
	}
	plain := &node{pkg: &Package{Dir: "/work/m", GoFiles: []string{"a.go"}}}
	if got := plain.sourcePath("/other/m/a.go"); got != "/other/m/a.go" {
		t.Errorf("pure Go package rewrote %q", got)
	}
}

func TestAModuleWithoutAGoDirectiveIsCheckedAsGo116(t *testing.T) {
	for _, tc := range []struct {
		mod  *Module
		want string
	}{
		{&Module{Path: "m"}, "go1.16"},
		{&Module{Path: "m", GoVersion: "1.22"}, "go1.22"},
		{nil, ""},
	} {
		if got := (&node{pkg: &Package{Module: tc.mod}}).goVersion(); got != tc.want {
			t.Errorf("goVersion(%+v) = %q, want %q", tc.mod, got, tc.want)
		}
	}
}
