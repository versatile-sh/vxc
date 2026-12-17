package app_test

import (
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/test/app"
)

func leavesChild(seconds string) string {
	return "package a\n\nimport (\n\t\"os\"\n\t\"os/exec\"\n\t\"testing\"\n)\n\nfunc TestLeave(t *testing.T) {\n\tc := exec.Command(\"sleep\", \"" + seconds +
		"\")\n\tc.Stdout, c.Stderr = os.Stdout, os.Stderr\n\tif err := c.Start(); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n"
}

func TestAChildThatHoldsTheOutputIsWaitedForAsLongAsGoTestDoes(t *testing.T) {
	t.Cleanup(app.ShortenKill(time.Second, 100*time.Millisecond))
	dir := coverRepo(t, map[string]string{"go.mod": modOf, "a_test.go": leavesChild("1")})
	for _, build := range []string{"go", "scheduled"} {
		code, out, errOut := run(t, dir, "-all", "-build", build, "./...", "--", "-count=1", "-timeout=30s")
		if code != 0 {
			t.Errorf("%s: code %d for a child that ends within a tenth of -timeout\n%s%s", build, code, out, errOut)
		}
	}
	write(t, dir, map[string]string{"a_test.go": leavesChild("5")})
	code, out, errOut := run(t, dir, "-all", "./...", "--", "-count=1", "-timeout=5s")
	if code != 1 || !strings.Contains(out, "*** Test I/O incomplete 500ms after exiting.") {
		t.Errorf("code %d, want go's failure for a child that stays longer\n%s%s", code, out, errOut)
	}
}
