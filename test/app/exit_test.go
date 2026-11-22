package app_test

import (
	"strings"
	"testing"
)

func TestExitWithoutTrailingNewlineEndsTheLineBeforeFail(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"go.mod":      "module example.com/p\n\ngo 1.22\n",
		"p/p.go":      "package p\n",
		"p/p_test.go": "package p\n\nimport (\n\t\"fmt\"\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestP(t *testing.T) {\n\tfmt.Print(\"partial\")\n\tos.Exit(3)\n}\n",
	})
	code, out, errOut := run(t, dir, "-all", "-cache", t.TempDir())
	if code != 1 || !strings.Contains(out, "partial\nFAIL\texample.com/p/p\t") {
		t.Fatalf("the partial line must end before the FAIL line, as under go test: code %d out %q err %q", code, out, errOut)
	}
}
