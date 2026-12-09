package app_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/internal/vxlinttest"
	"github.com/versatile-sh/vxc/lint/app/typedhost"
)

func vendoredReplace(t *testing.T, mode string) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":                                "module example.com/m\n\ngo 1.22\n\nrequire example.com/dep v1.0.0\n\nreplace example.com/dep => ./dep\n",
		"app/app.go":                            "package app\n\nimport _ \"example.com/dep/store\"\n",
		"dep/go.mod":                            "module example.com/dep\n\ngo 1.22\n",
		"dep/bad/bad.go":                        "package bad\n\nvar X int = \"s\"\n",
		"dep/store/store.go":                    "package store\n\nimport _ \"example.com/dep/bad\"\n",
		"vendor/modules.txt":                    "# example.com/dep v1.0.0 => ./dep\n## explicit; go 1.22\nexample.com/dep/bad\nexample.com/dep/store\n# example.com/dep => ./dep\n",
		"vendor/example.com/dep/bad/bad.go":     "package bad\n\nvar X int = \"s\"\n",
		"vendor/example.com/dep/store/store.go": "package store\n\nimport _ \"example.com/dep/bad\"\n",
	}
	if mode != "" {
		files[".golangci.yml"] = "version: \"2\"\nrun:\n  modules-download-mode: " + mode + "\nlinters:\n  default: none\n  enable: [unused]\n"
	} else {
		files[".golangci.yml"] = "version: \"2\"\nlinters:\n  default: none\n  enable: [unused]\n"
	}
	vxlinttest.Write(t, dir, files)
	return dir
}

func TestModulesDownloadModeChoosesWhereThePackagesAreLoadedFrom(t *testing.T) {
	cases := []struct {
		mode, origin string
		vendored     bool
	}{
		{"mod", "dep/store/store.go:3:10", false},
		{"readonly", "dep/store/store.go:3:10", false},
		{"vendor", "vendor/example.com/dep/store/store.go:3:10", true},
		{"", "vendor/example.com/dep/store/store.go:3:10", true},
	}
	for _, c := range cases {
		name := c.mode
		if name == "" {
			name = "absent"
		}
		t.Run(name, func(t *testing.T) {
			dir := vendoredReplace(t, c.mode)
			out, errOut, _ := lint("-config", filepath.Join(dir, ".golangci.yml"), dir)
			if !strings.Contains(out, "/"+c.origin) {
				t.Fatalf("want the import to fail at %s, got %q (stderr %q)", c.origin, out, errOut)
			}
			if strings.Contains(out, "vendor/example.com") != c.vendored {
				t.Fatalf("vendored = %t, want %t: %s", !c.vendored, c.vendored, out)
			}
		})
	}
}

func deprecatedVendored(t *testing.T, mode string) string {
	t.Helper()
	dir := t.TempDir()
	cfg := "version: \"2\"\nlinters:\n  default: none\n  enable: [staticcheck]\n"
	if mode != "" {
		cfg = "version: \"2\"\nrun:\n  modules-download-mode: " + mode + "\nlinters:\n  default: none\n  enable: [staticcheck]\n"
	}
	vxlinttest.Write(t, dir, map[string]string{
		".golangci.yml":                         cfg,
		"go.mod":                                "module example.com/m\n\ngo 1.22\n\nrequire example.com/dep v1.0.0\n\nreplace example.com/dep => ./dep\n",
		"app/app.go":                            "package app\n\nimport \"example.com/dep/store\"\n\nvar N = store.Name()\n",
		"dep/go.mod":                            "module example.com/dep\n\ngo 1.22\n",
		"dep/store/store.go":                    "package store\n\nfunc Name() int { return 1 }\n",
		"vendor/modules.txt":                    "# example.com/dep v1.0.0 => ./dep\n## explicit; go 1.22\nexample.com/dep/store\n# example.com/dep => ./dep\n",
		"vendor/example.com/dep/store/store.go": "package store\n\n// Deprecated: use Other.\nfunc Name() int { return 1 }\n",
	})
	return dir
}

func TestModulesDownloadModeReachesTheTypedAnalyzers(t *testing.T) {
	cases := []struct {
		mode       string
		deprecated bool
	}{{"mod", false}, {"readonly", false}, {"vendor", true}, {"", true}}
	for _, c := range cases {
		name := c.mode
		if name == "" {
			name = "absent"
		}
		t.Run(name, func(t *testing.T) {
			dir := deprecatedVendored(t, c.mode)
			out, _, _ := lint("-config", filepath.Join(dir, ".golangci.yml"), dir)
			if got := strings.Contains(out, "SA1019"); got != c.deprecated {
				t.Fatalf("SA1019 reported = %t, want %t: %s", got, c.deprecated, out)
			}
		})
	}
}

func exitStatus(dir string, args ...string) (int, string) {
	var out, errOut strings.Builder
	status := app.Tool{Host: typedhost.Host{}}.Main("vxlint", append(append([]string{"-format", "text"}, args...), dir), &out, &errOut)
	return status, errOut.String()
}

func TestModulesDownloadModeModOnAWorkspaceFailsLikeGolangciLint(t *testing.T) {
	for _, loader := range []string{"kit", "go-list"} {
		t.Run(loader, func(t *testing.T) {
			dir := t.TempDir()
			vxlinttest.Write(t, dir, map[string]string{
				"go.work":           "go 1.22\n\nuse ./app\n",
				"app/go.mod":        "module example.com/app\n\ngo 1.22\n",
				"app/main.go":       "package main\n\nfunc main() {}\n",
				"app/.golangci.yml": "version: \"2\"\nrun:\n  modules-download-mode: mod\nlinters:\n  default: none\n  enable: [unused]\n",
			})
			app := filepath.Join(dir, "app")
			status, errOut := exitStatus(app, "-loader", loader, "-config", filepath.Join(app, ".golangci.yml"))
			want := `-mod may only be set to readonly or vendor when in workspace mode, but it is set to \"mod\"`
			if status != 3 || !strings.Contains(errOut, `level=error msg="Running error: context loading failed`) || !strings.Contains(errOut, want) {
				t.Fatalf("status %d, want 3 with golangci-lint's message: %s", status, errOut)
			}
		})
	}
}

func TestModulesDownloadModeVendorWithoutAVendorFolderFailsLikeGolangciLint(t *testing.T) {
	dir := t.TempDir()
	vxlinttest.Write(t, dir, map[string]string{
		"go.mod":             "module example.com/m\n\ngo 1.22\n\nrequire example.com/dep v1.0.0\n\nreplace example.com/dep => ./dep\n",
		"app/app.go":         "package app\n\nimport _ \"example.com/dep/store\"\n",
		"dep/go.mod":         "module example.com/dep\n\ngo 1.22\n",
		"dep/store/store.go": "package store\n",
		".golangci.yml":      "version: \"2\"\nrun:\n  modules-download-mode: vendor\nlinters:\n  default: none\n  enable: [unused]\n",
	})
	status, errOut := exitStatus(dir, "-config", filepath.Join(dir, ".golangci.yml"))
	if status != 3 || !strings.Contains(errOut, "inconsistent vendoring") {
		t.Fatalf("status %d, want 3 with the go command's inconsistent vendoring: %s", status, errOut)
	}
}

func TestModulesDownloadModeOverridesGOFLAGSMod(t *testing.T) {
	dir := vendoredReplace(t, "vendor")
	t.Setenv("GOFLAGS", "-mod=mod")
	out, _, _ := lint("-config", filepath.Join(dir, ".golangci.yml"), dir)
	if !strings.Contains(out, "vendor/example.com/dep/store/store.go:3:10") {
		t.Fatalf("the config's vendor does not win over GOFLAGS -mod=mod: %s", out)
	}
}

func TestGOFLAGSWithANonFlagTokenFailsLikeGolangciLint(t *testing.T) {
	for _, mode := range []string{"", "mod"} {
		t.Run("mode="+mode, func(t *testing.T) {
			dir := vendoredReplace(t, mode)
			t.Setenv("GOFLAGS", `-ldflags=-X\ a=b`)
			status, errOut := exitStatus(dir, "-config", filepath.Join(dir, ".golangci.yml"))
			if status != 3 || !strings.Contains(errOut, `level=error msg="Running error: context loading failed`) || !strings.Contains(errOut, `go: parsing $GOFLAGS: non-flag \"a=b\"`) {
				t.Fatalf("status %d, want 3 with golangci-lint's GOFLAGS message: %s", status, errOut)
			}
		})
	}
}

func TestValidSpacedGOFLAGSLoadsAsBefore(t *testing.T) {
	dir := vendoredReplace(t, "mod")
	t.Setenv("GOFLAGS", "-buildvcs=false  -tags=x")
	status, errOut := exitStatus(dir, "-config", filepath.Join(dir, ".golangci.yml"))
	if status != 1 || strings.Contains(errOut, "context loading failed") {
		t.Fatalf("status %d, want the typed findings of a valid GOFLAGS: %s", status, errOut)
	}
}
