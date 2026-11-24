package app_test

import (
	"strings"
	"testing"
)

func TestAllWithDryRunRunsNothing(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, map[string]string{"go.mod": "module example.com/d\n\ngo 1.22\n", "d/d.go": "package d\n", "d/d_test.go": "package d\n\nimport \"testing\"\n\nfunc TestRan(t *testing.T) { t.Fatal(\"ran\") }\n"})
	code, out, errOut := run(t, dir, "-all", "-dry-run")
	if code != 0 || strings.TrimSpace(out) != "./..." || strings.Contains(out+errOut, "ran") {
		t.Fatalf("-all -dry-run executed tests: code %d out %q err %q", code, out, errOut)
	}
}

func TestAllWithDryRunJSONKeepsEmptyListsEmpty(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, map[string]string{"go.mod": "module example.com/d\n\ngo 1.22\n", "d/d.go": "package d\n"})
	code, out, errOut := run(t, dir, "-all", "-dry-run", "-format", "json")
	if code != 0 || strings.Contains(out, "null") || !strings.Contains(out, `"selected": []`) {
		t.Fatalf("code %d out %q err %q", code, out, errOut)
	}
}
