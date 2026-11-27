// Package native lists the analyzers ported into vxc, each reporting exactly what the hosted upstream one of its name
// reports: Checks take no settings, Linters are hosted linters ported with their settings.
package native

import (
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/errcheck"
	"github.com/versatile-sh/vxc/lint/typed/native/exhaustive"
	"github.com/versatile-sh/vxc/lint/typed/native/interfacebloat"
	"github.com/versatile-sh/vxc/lint/typed/native/misspell"
	"github.com/versatile-sh/vxc/lint/typed/native/nilness"
	"github.com/versatile-sh/vxc/lint/typed/native/nlreturn"
	"github.com/versatile-sh/vxc/lint/typed/native/promlinter"
	"github.com/versatile-sh/vxc/lint/typed/native/qf1001"
	"github.com/versatile-sh/vxc/lint/typed/native/qf1002"
	"github.com/versatile-sh/vxc/lint/typed/native/qf1003"
	"github.com/versatile-sh/vxc/lint/typed/native/qf1004"
	"github.com/versatile-sh/vxc/lint/typed/native/qf1005"
	"github.com/versatile-sh/vxc/lint/typed/native/qf1006"
	"github.com/versatile-sh/vxc/lint/typed/native/qf1007"
	"github.com/versatile-sh/vxc/lint/typed/native/qf1008"
	"github.com/versatile-sh/vxc/lint/typed/native/qf1009"
	"github.com/versatile-sh/vxc/lint/typed/native/qf1010"
	"github.com/versatile-sh/vxc/lint/typed/native/qf1011"
	"github.com/versatile-sh/vxc/lint/typed/native/qf1012"
	"github.com/versatile-sh/vxc/lint/typed/native/s1000"
	"github.com/versatile-sh/vxc/lint/typed/native/s1001"
	"github.com/versatile-sh/vxc/lint/typed/native/s1002"
	"github.com/versatile-sh/vxc/lint/typed/native/s1003"
	"github.com/versatile-sh/vxc/lint/typed/native/s1004"
	"github.com/versatile-sh/vxc/lint/typed/native/s1005"
	"github.com/versatile-sh/vxc/lint/typed/native/s1006"
	"github.com/versatile-sh/vxc/lint/typed/native/s1007"
	"github.com/versatile-sh/vxc/lint/typed/native/s1008"
	"github.com/versatile-sh/vxc/lint/typed/native/s1009"
	"github.com/versatile-sh/vxc/lint/typed/native/s1010"
	"github.com/versatile-sh/vxc/lint/typed/native/s1012"
	"github.com/versatile-sh/vxc/lint/typed/native/s1016"
	"github.com/versatile-sh/vxc/lint/typed/native/s1017"
	"github.com/versatile-sh/vxc/lint/typed/native/s1018"
	"github.com/versatile-sh/vxc/lint/typed/native/s1019"
	"github.com/versatile-sh/vxc/lint/typed/native/s1020"
	"github.com/versatile-sh/vxc/lint/typed/native/s1021"
	"github.com/versatile-sh/vxc/lint/typed/native/s1023"
	"github.com/versatile-sh/vxc/lint/typed/native/s1024"
	"github.com/versatile-sh/vxc/lint/typed/native/s1028"
	"github.com/versatile-sh/vxc/lint/typed/native/s1029"
	"github.com/versatile-sh/vxc/lint/typed/native/s1030"
	"github.com/versatile-sh/vxc/lint/typed/native/s1031"
	"github.com/versatile-sh/vxc/lint/typed/native/s1032"
	"github.com/versatile-sh/vxc/lint/typed/native/s1033"
	"github.com/versatile-sh/vxc/lint/typed/native/s1034"
	"github.com/versatile-sh/vxc/lint/typed/native/s1035"
	"github.com/versatile-sh/vxc/lint/typed/native/s1036"
	"github.com/versatile-sh/vxc/lint/typed/native/s1037"
	"github.com/versatile-sh/vxc/lint/typed/native/s1038"
	"github.com/versatile-sh/vxc/lint/typed/native/s1039"
	"github.com/versatile-sh/vxc/lint/typed/native/s1040"
	"github.com/versatile-sh/vxc/lint/typed/native/sa1001"
	"github.com/versatile-sh/vxc/lint/typed/native/sa1004"
	"github.com/versatile-sh/vxc/lint/typed/native/sa1005"
	"github.com/versatile-sh/vxc/lint/typed/native/sa1006"
	"github.com/versatile-sh/vxc/lint/typed/native/sa1008"
	"github.com/versatile-sh/vxc/lint/typed/native/sa1012"
	"github.com/versatile-sh/vxc/lint/typed/native/sa1013"
	"github.com/versatile-sh/vxc/lint/typed/native/sa1016"
	"github.com/versatile-sh/vxc/lint/typed/native/sa1019"
	"github.com/versatile-sh/vxc/lint/typed/native/sa2000"
	"github.com/versatile-sh/vxc/lint/typed/native/sa2001"
	"github.com/versatile-sh/vxc/lint/typed/native/sa3000"
	"github.com/versatile-sh/vxc/lint/typed/native/sa3001"
	"github.com/versatile-sh/vxc/lint/typed/native/sa4000"
	"github.com/versatile-sh/vxc/lint/typed/native/sa4001"
	"github.com/versatile-sh/vxc/lint/typed/native/sa4003"
	"github.com/versatile-sh/vxc/lint/typed/native/sa4004"
	"github.com/versatile-sh/vxc/lint/typed/native/sa4011"
	"github.com/versatile-sh/vxc/lint/typed/native/sa4013"
	"github.com/versatile-sh/vxc/lint/typed/native/sa4014"
	"github.com/versatile-sh/vxc/lint/typed/native/sa4016"
	"github.com/versatile-sh/vxc/lint/typed/native/sa4019"
	"github.com/versatile-sh/vxc/lint/typed/native/sa4020"
	"github.com/versatile-sh/vxc/lint/typed/native/sa4021"
	"github.com/versatile-sh/vxc/lint/typed/native/sa4022"
	"github.com/versatile-sh/vxc/lint/typed/native/sa4024"
	"github.com/versatile-sh/vxc/lint/typed/native/sa4025"
	"github.com/versatile-sh/vxc/lint/typed/native/sa4026"
	"github.com/versatile-sh/vxc/lint/typed/native/sa4027"
	"github.com/versatile-sh/vxc/lint/typed/native/sa4028"
	"github.com/versatile-sh/vxc/lint/typed/native/sa4029"
	"github.com/versatile-sh/vxc/lint/typed/native/sa4030"
	"github.com/versatile-sh/vxc/lint/typed/native/sa4032"
	"github.com/versatile-sh/vxc/lint/typed/native/sa5001"
	"github.com/versatile-sh/vxc/lint/typed/native/sa5002"
	"github.com/versatile-sh/vxc/lint/typed/native/sa5003"
	"github.com/versatile-sh/vxc/lint/typed/native/sa5004"
	"github.com/versatile-sh/vxc/lint/typed/native/sa5008"
	"github.com/versatile-sh/vxc/lint/typed/native/sa6003"
	"github.com/versatile-sh/vxc/lint/typed/native/sa6005"
	"github.com/versatile-sh/vxc/lint/typed/native/sa6006"
	"github.com/versatile-sh/vxc/lint/typed/native/sa9001"
	"github.com/versatile-sh/vxc/lint/typed/native/sa9002"
	"github.com/versatile-sh/vxc/lint/typed/native/sa9003"
	"github.com/versatile-sh/vxc/lint/typed/native/sa9004"
	"github.com/versatile-sh/vxc/lint/typed/native/sa9006"
	"github.com/versatile-sh/vxc/lint/typed/native/sa9009"
	"github.com/versatile-sh/vxc/lint/typed/native/sa9010"
	"github.com/versatile-sh/vxc/lint/typed/native/st1000"
	"github.com/versatile-sh/vxc/lint/typed/native/st1001"
	"github.com/versatile-sh/vxc/lint/typed/native/st1003"
	"github.com/versatile-sh/vxc/lint/typed/native/st1006"
	"github.com/versatile-sh/vxc/lint/typed/native/st1008"
	"github.com/versatile-sh/vxc/lint/typed/native/st1011"
	"github.com/versatile-sh/vxc/lint/typed/native/st1012"
	"github.com/versatile-sh/vxc/lint/typed/native/st1013"
	"github.com/versatile-sh/vxc/lint/typed/native/st1015"
	"github.com/versatile-sh/vxc/lint/typed/native/st1016"
	"github.com/versatile-sh/vxc/lint/typed/native/st1017"
	"github.com/versatile-sh/vxc/lint/typed/native/st1018"
	"github.com/versatile-sh/vxc/lint/typed/native/st1019"
	"github.com/versatile-sh/vxc/lint/typed/native/st1020"
	"github.com/versatile-sh/vxc/lint/typed/native/st1021"
	"github.com/versatile-sh/vxc/lint/typed/native/st1022"
	"github.com/versatile-sh/vxc/lint/typed/native/st1023"
	"github.com/versatile-sh/vxc/lint/typed/native/testifylint"
	"github.com/versatile-sh/vxc/lint/typed/native/thelper"
	"github.com/versatile-sh/vxc/lint/typed/native/unconvert"
	"github.com/versatile-sh/vxc/lint/typed/native/unparam"
	"github.com/versatile-sh/vxc/lint/typed/native/unqueryvet"
	"github.com/versatile-sh/vxc/lint/typed/native/usetesting"
	"github.com/versatile-sh/vxc/lint/typed/native/varnamelen"
	"github.com/versatile-sh/vxc/lint/typed/native/wastedassign"
)

// Checks holds the ported checks, each under the name of the hosted analyzer it replaces.
var Checks = []*analysis.Analyzer{
	nilness.Analyzer,
	qf1001.Analyzer,
	qf1002.Analyzer,
	qf1003.Analyzer,
	qf1004.Analyzer,
	qf1005.Analyzer,
	qf1006.Analyzer,
	qf1007.Analyzer,
	qf1008.Analyzer,
	qf1009.Analyzer,
	qf1010.Analyzer,
	qf1011.Analyzer,
	qf1012.Analyzer,
	s1000.Analyzer,
	s1001.Analyzer,
	s1002.Analyzer,
	s1003.Analyzer,
	s1004.Analyzer,
	s1005.Analyzer,
	s1006.Analyzer,
	s1007.Analyzer,
	s1008.Analyzer,
	s1009.Analyzer,
	s1010.Analyzer,
	s1012.Analyzer,
	s1016.Analyzer,
	s1017.Analyzer,
	s1018.Analyzer,
	s1019.Analyzer,
	s1020.Analyzer,
	s1021.Analyzer,
	s1023.Analyzer,
	s1024.Analyzer,
	s1028.Analyzer,
	s1029.Analyzer,
	s1030.Analyzer,
	s1031.Analyzer,
	s1032.Analyzer,
	s1033.Analyzer,
	s1034.Analyzer,
	s1035.Analyzer,
	s1036.Analyzer,
	s1037.Analyzer,
	s1038.Analyzer,
	s1039.Analyzer,
	s1040.Analyzer,
	sa1001.Analyzer,
	sa1004.Analyzer,
	sa1005.Analyzer,
	sa1006.Analyzer,
	sa1008.Analyzer,
	sa1012.Analyzer,
	sa1013.Analyzer,
	sa1016.Analyzer,
	sa1019.Analyzer,
	sa2000.Analyzer,
	sa2001.Analyzer,
	sa3000.Analyzer,
	sa3001.Analyzer,
	sa4000.Analyzer,
	sa4001.Analyzer,
	sa4003.Analyzer,
	sa4004.Analyzer,
	sa4011.Analyzer,
	sa4013.Analyzer,
	sa4014.Analyzer,
	sa4016.Analyzer,
	sa4019.Analyzer,
	sa4020.Analyzer,
	sa4021.Analyzer,
	sa4022.Analyzer,
	sa4024.Analyzer,
	sa4025.Analyzer,
	sa4026.Analyzer,
	sa4027.Analyzer,
	sa4028.Analyzer,
	sa4029.Analyzer,
	sa4030.Analyzer,
	sa4032.Analyzer,
	sa5001.Analyzer,
	sa5002.Analyzer,
	sa5003.Analyzer,
	sa5004.Analyzer,
	sa5008.Analyzer,
	sa6003.Analyzer,
	sa6005.Analyzer,
	sa6006.Analyzer,
	sa9001.Analyzer,
	sa9002.Analyzer,
	sa9003.Analyzer,
	sa9004.Analyzer,
	sa9006.Analyzer,
	sa9009.Analyzer,
	sa9010.Analyzer,
	st1000.Analyzer,
	st1001.Analyzer,
	st1003.Analyzer,
	st1006.Analyzer,
	st1008.Analyzer,
	st1011.Analyzer,
	st1012.Analyzer,
	st1013.Analyzer,
	st1015.Analyzer,
	st1016.Analyzer,
	st1017.Analyzer,
	st1018.Analyzer,
	st1019.Analyzer,
	st1020.Analyzer,
	st1021.Analyzer,
	st1022.Analyzer,
	st1023.Analyzer,
	wastedassign.Analyzer,
}

// Linter is a ported hosted linter: the analyzer with the default settings and Configure, which builds it from the
// linters.settings entry its hosted analyzer reads.
type Linter struct {
	Analyzer  *analysis.Analyzer
	Configure func(settings map[string]any) (*analysis.Analyzer, error)
}

// Linters holds the ported hosted linters, each under the name of the linter it replaces.
var Linters = []Linter{
	{Analyzer: errcheck.Analyzer, Configure: errcheck.Configure},
	{Analyzer: nlreturn.Analyzer, Configure: nlreturn.Configure},
	{Analyzer: exhaustive.Analyzer, Configure: exhaustive.Configure},
	{Analyzer: interfacebloat.Analyzer, Configure: interfacebloat.Configure},
	{Analyzer: unparam.Analyzer, Configure: unparam.Configure},
	{Analyzer: misspell.Analyzer, Configure: misspell.Configure},
	{Analyzer: promlinter.Analyzer, Configure: promlinter.Configure},
	{Analyzer: testifylint.Analyzer, Configure: testifylint.Configure},
	{Analyzer: varnamelen.Analyzer, Configure: varnamelen.Configure},
	{Analyzer: thelper.Analyzer, Configure: thelper.Configure},
	{Analyzer: unconvert.Analyzer, Configure: unconvert.Configure},
	{Analyzer: usetesting.Analyzer, Configure: usetesting.Configure},
	{Analyzer: unqueryvet.Analyzer, Configure: unqueryvet.Configure},
}
