package host

import (
	"flag"
	"os"
	"path/filepath"
	"strings"

	gochecksumtype "github.com/alecthomas/go-check-sumtype"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func gochecksumtypeLinter() Linter {
	build := func(s typedapi.GochecksumtypeSettings) (*analysis.Analyzer, error) {
		a := *gochecksumtype.Analyzer
		a.Name = "gochecksumtype"
		a.Flags = flag.FlagSet{}
		a.Flags.Bool("default-signifies-exhaustive", s.DefaultSignifiesExhaustive, "")
		a.Flags.Bool("include-shared-interfaces", s.IncludeSharedInterfaces, "")
		run := a.Run
		a.Run = func(pass *analysis.Pass) (any, error) {
			wd, err := os.Getwd()
			if err != nil {
				return run(pass)
			}
			p, report := *pass, pass.Report
			p.Report = func(d analysis.Diagnostic) {
				d.Message = strings.ReplaceAll(d.Message, wd+string(filepath.Separator), "")
				report(d)
			}
			return run(&p)
		}
		return &a, nil
	}
	return looseLinter("gochecksumtype", defaultOf("gochecksumtype", typedapi.DecodeGochecksumtype, build), typedapi.DecodeGochecksumtype, build)
}
