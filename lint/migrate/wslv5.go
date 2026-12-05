package migrate

import (
	"errors"

	"github.com/versatile-sh/vxc/lint/typed/native/wslv5"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

func keptOnGolangci(name string, s, issues map[string]any) string {
	if name == "wrapcheck" && !wrapcheckReadable(s) {
		return "a value golangci-lint coerces or a pattern that does not compile: golangci-lint words the outcome, so it keeps running wrapcheck"
	}
	if name != "wsl_v5" && name != "tagliatelle" {
		return ""
	}
	_, _, err := typedapi.WithoutUnknownKeys(name, s)
	if _, ok := errors.AsType[*typedapi.TypeError](err); ok {
		return "a setting of the wrong type: golangci-lint words the config error, so it keeps running " + name
	}
	if name != "wsl_v5" {
		return ""
	}
	if !wslV5ChecksValid(s) {
		return "a check name wsl_v5 does not know: golangci-lint reports it, so it keeps running wsl_v5"
	}
	if fix, _ := looseBool(issues["fix"]); fix {
		return "issues.fix is on: golangci-lint rewrites the files with wsl_v5's fixes, so it keeps running wsl_v5"
	}
	return ""
}

func wslV5ChecksValid(s map[string]any) bool {
	cfg, err := typedapi.DecodeSettings[typedapi.WslV5Settings]("wsl_v5", s)
	if err != nil {
		return true
	}
	return wslv5.ValidChecks(cfg)
}
