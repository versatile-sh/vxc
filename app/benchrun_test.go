package app_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/go-versatile/app"
)

func benchSuite(t *testing.T, dir, body string) string {
	t.Helper()
	suite := filepath.Join(dir, "s.json")
	if err := os.WriteFile(suite, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return suite
}

func TestBenchDropsRunsWithAnExitOutsideTheAcceptedSet(t *testing.T) {
	suite := benchSuite(t, t.TempDir(), `{"name":"s","dir":".","runs":2,"commands":[{"name":"bad","argv":["sh","-c","exit 2"]},{"name":"good","argv":["sh","-c","exit 1"]},{"name":"custom","ok_exit":[2],"argv":["sh","-c","exit 2"]}]}`)
	var out, errOut bytes.Buffer
	err := app.Bench([]string{"run", suite}, &out, &errOut)
	if err == nil || !strings.Contains(err.Error(), "bad") || strings.Contains(err.Error(), "good") || strings.Contains(err.Error(), "custom") {
		t.Fatalf("err = %v, want only the command with no valid sample", err)
	}
	if !strings.Contains(errOut.String(), "exit 2 is not in the accepted set") || !strings.Contains(errOut.String(), "runs=2 cold_n=0 failed=0") {
		t.Fatalf("diagnostics:\n%s", errOut.String())
	}
}

func TestBenchDropsAKilledRunAndKeepsTheValidOnes(t *testing.T) {
	dir := t.TempDir()
	script := "if [ -e " + filepath.Join(dir, "flag") + " ]; then exit 0; else touch " + filepath.Join(dir, "flag") + "; kill -9 $$$$; fi"
	suite := benchSuite(t, dir, `{"name":"s","dir":".","runs":3,"commands":[{"name":"flaky","argv":["sh","-c","`+script+`"]}]}`)
	var out, errOut bytes.Buffer
	if err := app.Bench([]string{"run", suite}, &out, &errOut); err != nil {
		t.Fatalf("%v\n%s", err, errOut.String())
	}
	if !strings.Contains(errOut.String(), "runs=2 cold_n=0 failed=1") {
		t.Fatalf("diagnostics:\n%s", errOut.String())
	}
}
