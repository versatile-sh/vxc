package app_test

import "testing"

func TestAPackageThatOnlyGoRefusesFailsInTheScheduledBuildToo(t *testing.T) {
	for name, c := range map[string]struct {
		want  string
		files map[string]string
	}{
		"a test imports a program": {"is a program, not an importable package", map[string]string{
			"go.mod": modOf, "cmd/main.go": "package main\n\nfunc main() {}\n", "a_test.go": "package a\n\nimport (\n\t\"testing\"\n\n\t_ \"example.com/a/cmd\"\n)\n\nfunc TestA(t *testing.T) {}\n"}},
		"an external test imports a program": {"is a program, not an importable package", map[string]string{
			"go.mod": modOf, "a.go": "package a\n", "cmd/main.go": "package main\n\nfunc main() {}\n", "x_test.go": "package a_test\n\nimport (\n\t\"testing\"\n\n\t_ \"example.com/a/cmd\"\n)\n\nfunc TestA(t *testing.T) {}\n"}},
		"unknown go:debug line in a test": {"invalid //go:debug", map[string]string{"go.mod": modOf, "a_test.go": "//go:debug nosuch=1\n\npackage a\n\n" + passing}},
	} {
		t.Run(name, func(t *testing.T) { failsAsGoTest(t, coverRepo(t, c.files), c.want) })
	}
}

func TestAKnownGoDebugLineStillPasses(t *testing.T) {
	dir := coverRepo(t, map[string]string{"go.mod": modOf, "a_test.go": "//go:debug panicnil=1\n\npackage a\n\nimport \"testing\"\n\nfunc TestNil(t *testing.T) {\n\tdefer func() {\n\t\tif r := recover(); r != nil {\n\t\t\tt.Fatal(r)\n\t\t}\n\t}()\n\tpanic(nil)\n}\n", "b/b_test.go": "package b\n\n" + passing})
	if first, again, out := answers(t, dir, "-build", "scheduled"); first != 0 || again != 0 {
		t.Errorf("codes %d and %d\n%s", first, again, out)
	}
}
