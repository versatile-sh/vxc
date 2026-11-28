// Package st1005 is staticcheck's ST1005 (honnef.co/go/tools v0.8.2) as vxc code, on vxc's IR: an error string that is
// capitalized or ends with punctuation or a newline.
package st1005

import (
	"go/constant"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/irreport"
	"github.com/versatile-sh/vxc/lint/typed/native/ir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/buildir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/irutil"
)

// Analyzer reports the calls of errors.New and fmt.Errorf outside tests whose constant message ends with punctuation or
// a newline, or starts with a capitalized word that is not a name of the package.
var Analyzer = &analysis.Analyzer{
	Name:     "ST1005",
	Doc:      "Incorrectly formatted error string",
	URL:      "https://staticcheck.dev/docs/checks/#ST1005",
	Requires: []*analysis.Analyzer{buildir.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	built := pass.ResultOf[buildir.Analyzer].(*buildir.IR)
	objNames := map[*ir.Package]map[string]bool{}
	objNames[built.Pkg] = map[string]bool{}
	for _, m := range built.Pkg.Members {
		if typ, ok := m.(*ir.Type); ok {
			objNames[built.Pkg][typ.Name()] = true
		}
	}
	for _, fn := range built.SrcFuncs {
		objNames[fn.Package()][fn.Name()] = true
	}

	for _, fn := range built.SrcFuncs {
		if check.InTest(pass, fn.Pos()) {
			continue
		}
		for _, block := range fn.Blocks {
		instrLoop:
			for _, ins := range block.Instrs {
				call, ok := ins.(*ir.Call)
				if !ok {
					continue
				}
				if !irutil.IsCallToAny(call.Common(), "errors.New", "fmt.Errorf") {
					continue
				}

				k, ok := call.Common().Args[0].(*ir.Const)
				if !ok {
					continue
				}

				s := constant.StringVal(k.Value)
				if len(s) == 0 {
					continue
				}
				switch s[len(s)-1] {
				case '.', ':', '!', '\n':
					irreport.Report(pass, call, "error strings should not end with punctuation or newlines")
				}
				before, _, ok0 := strings.Cut(s, " ")
				if !ok0 {
					continue
				}
				word := before
				first, n := utf8.DecodeRuneInString(word)
				if !unicode.IsUpper(first) {
					continue
				}
				for _, c := range word[n:] {
					if unicode.IsUpper(c) || unicode.IsDigit(c) {
						continue instrLoop
					}
				}

				if strings.ContainsRune(word, '(') {
					continue instrLoop
				}
				word = strings.TrimRightFunc(word, func(r rune) bool { return unicode.IsPunct(r) })
				if objNames[fn.Package()][word] {
					continue
				}

				irreport.Report(pass, call, "error strings should not be capitalized")
			}
		}
	}
	return nil, nil
}
