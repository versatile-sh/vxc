// Package sa9007 is staticcheck's SA9007: deleting a directory that shouldn't be deleted.
package sa9007

import (
	"fmt"
	"os"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/irreport"
	"github.com/versatile-sh/vxc/lint/typed/native/ir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/buildir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/irutil"
)

// Analyzer reports os.RemoveAll of the temporary directory or of the user's cache, config or home directory itself.
var Analyzer = &analysis.Analyzer{
	Name:     "SA9007",
	Doc:      "Deleting a directory that shouldn't be deleted",
	URL:      "https://staticcheck.dev/docs/checks/#SA9007",
	Requires: []*analysis.Analyzer{buildir.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, fn := range pass.ResultOf[buildir.Analyzer].(*buildir.IR).SrcFuncs {
		for _, b := range fn.Blocks {
			for _, instr := range b.Instrs {
				call, ok := instr.(ir.CallInstruction)
				if ok && irutil.IsCallTo(call.Common(), "os.RemoveAll") {
					removeAll(pass, call)
				}
			}
		}
	}
	return nil, nil
}

func directory(arg ir.Value) (kind, ex, callName string, ok bool) {
	switch arg := arg.(type) {
	case *ir.Call:
		callName = irutil.CallName(&arg.Call)
		if callName != "os.TempDir" {
			return "", "", "", false
		}
		return "temporary", os.TempDir(), callName, true
	case *ir.Extract:
		if arg.Index != 0 {
			return "", "", "", false
		}
		first, ok := arg.Tuple.(*ir.Call)
		if !ok {
			return "", "", "", false
		}
		callName = irutil.CallName(&first.Call)
		switch callName {
		case "os.UserCacheDir":
			ex, _ = os.UserCacheDir()
			return "cache", ex, callName, true
		case "os.UserConfigDir":
			ex, _ = os.UserConfigDir()
			return "config", ex, callName, true
		case "os.UserHomeDir":
			ex, _ = os.UserHomeDir()
			return "home", ex, callName, true
		}
	}
	return "", "", "", false
}

func removeAll(pass *analysis.Pass, call ir.CallInstruction) {
	arg := irutil.Flatten(call.Common().Args[0])
	kind, ex, callName, ok := directory(arg)
	if !ok {
		return
	}
	message := fmt.Sprintf("this call to os.RemoveAll deletes the user's entire %s directory, not a subdirectory therein", kind)
	detail := fmt.Sprintf("this call to %s returns the user's %s directory", callName, kind)
	if ex != "" {
		detail = fmt.Sprintf("this call to %s returns the user's %s directory, for example %s", callName, kind, ex)
	}
	var related []analysis.RelatedInformation
	if r, ok := irreport.Related(arg, detail); ok {
		related = append(related, r)
	}
	irreport.Report(pass, call, message, related...)
}
