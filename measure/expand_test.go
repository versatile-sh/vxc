package measure_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/go-versatile/measure"
)

func writeSuite(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "s.json")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadSuiteFailsOnAnUnsetVariable(t *testing.T) {
	path := writeSuite(t, `{"name":"s","dir":"${GV_TEST_ABSENT}","runs":1,"commands":[{"name":"a","argv":["${GV_TEST_ALSO_ABSENT}"]}]}`)
	_, err := measure.LoadSuite(path, func(string) (string, bool) { return "", false })
	if err == nil || !strings.Contains(err.Error(), "GV_TEST_ABSENT") || !strings.Contains(err.Error(), "GV_TEST_ALSO_ABSENT") {
		t.Fatalf("err = %v, want both unset names", err)
	}
}

func TestLoadSuiteStaysValidWhenAValueHoldsQuotes(t *testing.T) {
	path := writeSuite(t, `{"name":"s","dir":".","runs":1,"commands":[{"name":"a","argv":["${GV_Q}"]}]}`)
	s, err := measure.LoadSuite(path, func(string) (string, bool) { return `a"b`, true })
	if err != nil || s.Commands[0].Argv[0] != `a"b` {
		t.Fatalf("argv=%v err=%v", s.Commands, err)
	}
}
