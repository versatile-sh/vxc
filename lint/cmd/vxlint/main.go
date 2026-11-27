// Command vxlint is the vxc linter with the typed engine linked in: vxlint [flags] [dir].
package main

import (
	"os"

	"github.com/versatile-sh/vxc/kit/debug"
	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/typedhost"
	revivehost "github.com/versatile-sh/vxc/lint/host/revive"
)

func main() {
	stop := debug.Begin(os.Environ(), os.Stderr)
	code := app.Tool{Host: typedhost.Host{}, ReviveSettings: revivehost.SettingsFromFile}.Main("vxlint", os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}
