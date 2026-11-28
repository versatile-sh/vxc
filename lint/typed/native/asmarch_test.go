package native_test

import (
	"os"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/typed"
	"github.com/versatile-sh/vxc/lint/typed/native/asmdecl"
)

var asmTargets = []string{
	"linux/386", "linux/arm", "linux/mips64", "linux/s390x", "linux/ppc64", "linux/mipsle", "linux/loong64", "js/wasm", "linux/riscv64",
	"wasip1/wasm/wasm32",
}

func TestAsmdeclMatchesTheHostedOneOnEveryArchitecture(t *testing.T) {
	t.Parallel()
	pairs := []pair{{want: hosted["asmdecl"], got: asmdecl.Analyzer}}
	for _, target := range asmTargets {
		t.Run(target, func(t *testing.T) {
			t.Parallel()
			parts := strings.Split(target, "/")
			env := append(os.Environ(), "GOOS="+parts[0], "GOARCH="+parts[1], "GOFLAGS=")
			if len(parts) == 3 {
				env[len(env)-1] = "GOFLAGS=-tags=" + parts[2]
			}
			compared := 0
			for _, f := range fixtures(t) {
				if f.set != "upstream" || f.check != "asmdecl" {
					continue
				}
				dir := f.module(t)
				verdicts, _ := compare(t, dir, typed.GoList{Environ: env}, pairs)
				for _, v := range verdicts {
					for _, list := range [][]string{v.hosted, v.diffs} {
						for i := range list {
							list[i] = machineIndependent(list[i], dir)
						}
					}
					for _, d := range v.diffs {
						t.Errorf("%s: %s", f.dir, d)
					}
					compared += v.compared
				}
				f.recorded(t, "."+strings.Join(parts, "-"), verdicts)
			}
			if compared == 0 {
				t.Fatal("the hosted asmdecl reported nothing on its test data for " + target)
			}
			t.Logf("%d diagnostics compared", compared)
		})
	}
}
