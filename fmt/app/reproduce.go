package app

import (
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/mod/modfile"

	"github.com/versatile-sh/vxc/fmt/config"
	"github.com/versatile-sh/vxc/fmt/migrate"
)

var checked = []string{config.Gci, config.GoFmt, config.GoFumpt, config.GoImports}

// Reproduced returns the formatters of the golangci-lint config at golangci that Check reports exactly as golangci-lint
// run does from root; one it cannot reproduce stays with golangci-lint.
func Reproduced(root, golangci string) []string {
	res, err := migrate.Migrate(golangci)
	if err != nil || res.Config == "" {
		return nil
	}
	cfg, err := config.Parse([]byte(res.Config))
	if err != nil {
		return nil
	}
	var out []string
	for _, n := range checked {
		if cfg.Enabled(n) && reproduces(res, cfg, root, n) {
			out = append(out, n)
		}
	}
	return out
}

func reproduces(res *migrate.Result, cfg *config.Config, root, name string) bool {
	if res.Fix {
		return false
	}
	for _, n := range res.Notes {
		switch {
		case n.Status == "partial" && n.Setting == "settings."+name:
			return false
		case n.Status == "unsupported" && strings.Contains(n.Setting, "."):
			return false
		}
	}
	switch name {
	case config.GoFumpt:
		if _, ok := goModOf(root); !ok {
			return false
		}
		if _, ok := langVersion(root, res.RunGo); !ok {
			return false
		}
		x := cfg.Settings.GoFumpt.Extra
		return !x.GroupParams && !x.ClotheReturns && !x.BalanceCalls
	case config.Gci:
		_, ok := goModOf(root)
		return ok
	}
	return true
}

func goModOf(dir string) (*modfile.File, bool) {
	for d, prev := dir, ""; d != prev; d, prev = filepath.Dir(d), d {
		data, err := os.ReadFile(filepath.Clean(filepath.Join(d, "go.mod")))
		if err != nil {
			continue
		}
		mf, err := modfile.Parse("go.mod", data, nil)
		return mf, err == nil
	}
	return nil, false
}

func langVersion(root, runGo string) (string, bool) {
	if runGo != "" {
		return runGo, true
	}
	mf, ok := goModOf(root)
	switch {
	case !ok:
		return "", false
	case mf.Toolchain != nil && strings.HasPrefix(mf.Toolchain.Name, "go1"):
		return trimPrerelease(mf.Toolchain.Name), true
	case mf.Go != nil && mf.Go.Version != "":
		return mf.Go.Version, true
	}
	return "", false
}

func trimPrerelease(v string) string {
	raw := strings.TrimPrefix(v, "go")
	if i := strings.IndexFunc(raw, func(r rune) bool { return (r < '0' || r > '9') && r != '.' }); i >= 0 {
		raw = raw[:i]
	}
	return raw
}
