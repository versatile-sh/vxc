package golang

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestDerivedEnvironmentMatchesGoEnv(t *testing.T) {
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("no go command")
	}
	if goBin, err = filepath.EvalSymlinks(goBin); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	file := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	darwin := file("darwin", "GOOS=darwin\nGOFLAGS=-tags=x\nCGO_ENABLED=0\n")
	arch := file("arch", "# comment\nGOARCH=386\nbad line\nCGO_ENABLED=1\n")
	cases := []struct {
		name string
		env  map[string]string
	}{
		{"defaults", nil},
		{"cross", map[string]string{"GOOS": "windows", "GOARCH": "arm64"}},
		{"native explicit", map[string]string{"GOOS": "linux", "GOARCH": "amd64"}},
		{"goflags", map[string]string{"GOFLAGS": "-mod=mod -tags=a,b"}},
		{"env file", map[string]string{"GOENV": darwin}},
		{"env wins over file", map[string]string{"GOENV": arch, "GOARCH": "arm64"}},
		{"file cgo on a cross build", map[string]string{"GOENV": arch}},
		{"no env file", map[string]string{"GOENV": "off"}},
		{"cgo forced on a cross build", map[string]string{"GOOS": "windows", "CGO_ENABLED": "1"}},
		{"cgo off", map[string]string{"CGO_ENABLED": "0"}},
		{"no C compiler", map[string]string{"PATH": filepath.Dir(goBin), "CC": ""}},
		{"CC set, no C compiler", map[string]string{"PATH": filepath.Dir(goBin), "CC": "nonexistent-cc"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, k := range []string{"GOOS", "GOARCH", "GOFLAGS", "GOENV", "CGO_ENABLED"} {
				t.Setenv(k, "")
			}
			for k, v := range tc.env {
				t.Setenv(k, v)
			}
			raw, err := exec.Command(goBin, "env", "-json", "GOOS", "GOARCH", "CGO_ENABLED", "GOFLAGS").Output()
			if err != nil {
				t.Fatal(err)
			}
			want := map[string]string{}
			if err := json.Unmarshal(raw, &want); err != nil {
				t.Fatal(err)
			}
			got := goEnv()
			for _, k := range []string{"GOOS", "GOARCH", "CGO_ENABLED", "GOFLAGS"} {
				if got[k] != want[k] {
					t.Errorf("%s = %q, go env says %q", k, got[k], want[k])
				}
			}
		})
	}
}
