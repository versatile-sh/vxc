package app

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fakeToolchain(t *testing.T) (calls string) {
	t.Helper()
	dir := t.TempDir()
	calls = filepath.Join(dir, "calls")
	tool := filepath.Join(dir, "test2json")
	if err := os.WriteFile(tool, []byte("#!/bin/sh\necho \"tool $*\" >> "+calls+"\necho '{\"Action\":\"external\"}'\ncat >/dev/null\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	goShim := "#!/bin/sh\necho \"go $*\" >> " + calls + "\necho " + tool + "\n"
	if err := os.WriteFile(filepath.Join(dir, "go"), []byte(goShim), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return calls
}

func convertOnce(t *testing.T, version string) (string, string) {
	t.Helper()
	calls := fakeToolchain(t)
	conv := pickConverter(t.Context(), "", map[string]string{"GOVERSION": version})
	var out bytes.Buffer
	w, finish, err := conv("example.com/p", &out)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("\x16=== RUN   TestA\n")); err != nil {
		t.Fatal(err)
	}
	if err := finish(); err != nil {
		t.Fatal(err)
	}
	log, _ := os.ReadFile(calls)
	return out.String(), string(log)
}

func TestAToolchainTheConverterWasNotPortedFromFallsBackToTheGoTool(t *testing.T) {
	for _, v := range []string{"go1.26.4", "go1.28.0", "go1.2", "devel go1.28-abc", ""} {
		out, log := convertOnce(t, v)
		if !strings.Contains(log, "go tool -n test2json") || !strings.Contains(log, "tool -t -p example.com/p") || !strings.Contains(out, `"external"`) {
			t.Fatalf("%q must use go tool test2json:\n%s\n%s", v, log, out)
		}
	}
}

func TestThePortedToolchainConvertsInProcessWithoutTheGoTool(t *testing.T) {
	for _, v := range []string{"go1.27.0", "go1.27.3"} {
		out, log := convertOnce(t, v)
		if log != "" || !strings.Contains(out, `"Action":"run"`) {
			t.Fatalf("%q must convert in process:\n%s\n%s", v, log, out)
		}
	}
}

func TestTheGoToolIsResolvedOnTheFirstPackageAndOnlyOnce(t *testing.T) {
	calls := fakeToolchain(t)
	conv := pickConverter(t.Context(), "", map[string]string{"GOVERSION": "go1.26.4"})
	if log, _ := os.ReadFile(calls); len(log) != 0 {
		t.Fatalf("choosing the converter must not run the go tool, it ran:\n%s", log)
	}
	for _, pkg := range []string{"example.com/a", "example.com/b", "example.com/c"} {
		var out bytes.Buffer
		_, finish, err := conv(pkg, &out)
		if err != nil {
			t.Fatal(err)
		}
		if err := finish(); err != nil {
			t.Fatal(err)
		}
	}
	log, _ := os.ReadFile(calls)
	if n := strings.Count(string(log), "go tool -n test2json"); n != 1 {
		t.Fatalf("the go tool must be asked for the test2json path once for three packages, asked %d times:\n%s", n, log)
	}
}
