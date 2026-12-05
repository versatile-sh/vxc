package conformance

func v1SelectionScenarios() []gen {
	const (
		selfAssign = "package m\n\n// F returns x.\nfunc F(x int) int {\n\tx = x\n\n\treturn x\n}\n"
		boolCmp    = "package m\n\n// G reports b.\nfunc G(b bool) bool {\n\tif b == true {\n\t\treturn true\n\t}\n\n\treturn false\n}\n"
		both       = "package m\n\n// F returns x.\nfunc F(x int) int {\n\tx = x\n\n\treturn x\n}\n\n// G reports b.\nfunc G(b bool) bool {\n\tif b == true {\n\t\treturn true\n\t}\n\n\treturn false\n}\n"
		weakHash   = "package m\n\nimport \"crypto/md5\"\n\n// Sum hashes b.\nfunc Sum(b []byte) [16]byte {\n\treturn md5.Sum(b)\n}\n"
		noPeriod   = "package m\n\n// F returns n\nfunc F(n int) int {\n\treturn n\n}\n"
	)
	v1 := func(name, category, linters, summary, src string) gen {
		return golangci("v1-selection/"+name, category, "v1-selection native read-through v1-config", "", summary,
			".golangci.yml", "output:\n  show-stats: true\nlinters:\n"+linters, "a.go", src)
	}
	return []gen{
		v1("fast-drops-staticcheck", Success, "  fast: true\n",
			"a v1 config with fast: true runs no staticcheck, as golangci-lint migrate writes disable: [errcheck, govet, staticcheck, unused], so a self-assignment goes unreported", selfAssign),
		v1("fast-keeps-named-staticcheck", Finding, "  fast: true\n  enable: [staticcheck]\n",
			"a v1 config with fast: true that names staticcheck keeps it, as golangci-lint migrate leaves it out of disable: SA4018 on a self-assignment", selfAssign),
		v1("disable-staticcheck-stops-gosimple", Success, "  disable: [staticcheck]\n",
			"a v1 config that disables staticcheck runs no gosimple check either, as golangci-lint migrate folds gosimple into the staticcheck it disables", boolCmp),
		v1("disable-megacheck-alias", Success, "  disable: [megacheck]\n",
			"megacheck is the old name of staticcheck, gosimple and unused: a v1 config that disables it runs none of them, as golangci-lint migrate writes disable: [staticcheck, unused]", boolCmp),
		v1("only-gosimple-runs-staticcheck", Finding, "  disable-all: true\n  enable: [gosimple]\n",
			"a v1 config that enables only gosimple runs the SA checks too, as golangci-lint migrate writes enable: [staticcheck]: SA4018 and S1002", both),
		v1("disable-gas-alias", Success, "  presets: [bugs]\n  disable: [gas]\n",
			"gas is the old name of gosec: a v1 config with the bugs preset that disables gas runs no gosec, as golangci-lint migrate writes disable: [gosec]", weakHash),
		v1("enable-gas-alias", Finding, "  enable: [gas]\n",
			"gas is the old name of gosec: a v1 config that enables gas runs gosec, as golangci-lint migrate writes enable: [gosec]", weakHash),
		v1("disable-all-ignores-disable", Finding, "  disable-all: true\n  presets: [comment]\n  disable: [godot]\n",
			"under disable-all golangci-lint migrate ignores the disable list, so the comment preset keeps godot: a comment with no period is reported", noPeriod),
		v1("enable-all-drops-unknown-enable", Finding, "  enable-all: true\n  fast: true\n  enable: [GODOT]\n  disable: [wsl, wsl_v5, exhaustruct_v5, nlreturn, depguard, varnamelen, mnd, paralleltest, testpackage, nonamedreturns]\n",
			"names match exactly: under enable-all golangci-lint migrate drops an enable entry it does not know (GODOT), and godot runs through default: all", noPeriod),
	}
}
