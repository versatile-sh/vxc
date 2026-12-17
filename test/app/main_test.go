package app_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/test/app"
	"github.com/versatile-sh/vxc/test/linktool"
)

func TestMain(m *testing.M) {
	if handled, code := app.Serve(os.Args, os.Stdout, os.Stderr); handled {
		os.Exit(code)
	}
	dir, err := os.MkdirTemp("", "vxtest-vet-")
	if err != nil {
		panic(err)
	}
	if os.Getenv("VXTEST_PATCH_LINK") == "" && os.Getenv("CI") == "" && os.Getenv("GITHUB_ACTIONS") == "" {
		linker := builtLinker()
		if linker == "off" {
			fmt.Fprintln(os.Stderr, "no linker that patches is built here, so these tests run without it; `vxtest linktool` builds one")
		}
		os.Setenv("VXTEST_PATCH_LINK", linker)
	}
	os.Setenv("VXTEST_VET_CACHE", dir)
	os.Setenv("VXTEST_VXLINT", filepath.Join(dir, "no-vxlint"))
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func builtLinker() string {
	out, err := exec.Command("go", "env", "GOROOT", "GOVERSION", "GOTOOLDIR").Output()
	v := strings.Split(strings.TrimSpace(string(out)), "\n")
	cache, cerr := os.UserCacheDir()
	if err != nil || cerr != nil || len(v) != 3 {
		return "off"
	}
	path, err := linktool.Path(filepath.Join(cache, "vxc", "linkers"), linktool.Toolchain{GOROOT: v[0], Version: v[1], Tools: v[2]})
	if err != nil {
		return "off"
	}
	if ready, _ := linktool.Ready(path); !ready {
		return "off"
	}
	return path
}
