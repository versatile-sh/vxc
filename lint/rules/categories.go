package rules

import "github.com/versatile-sh/vxc/kit/config"

// Categories gives every rule its category: correctness (code that is wrong), suspicious (code that is probably wrong or hides
// an input), style (how code is written), perf (code that is slower than it needs to be), restriction (a construct the project
// bans) and pedantic (strict checks that can flag valid code). No rule is in correctness or perf yet.
var Categories = map[string]string{
	"doc-comment":   "style",
	"adr-ref":       "pedantic",
	"clock-seam":    "suspicious",
	"env-root":      "suspicious",
	"layout":        "restriction",
	"no-init":       "restriction",
	"forbid-call":   "restriction",
	"deny-import":   "restriction",
	"nolint-unused": "pedantic",
}

// Presets are the built-in configs that extends can name.
var Presets = map[string]string{
	"vxc:recommended": "categories:\n  correctness: error\n  suspicious: error\n  style: warn\n  perf: warn\n  restriction: off\n  pedantic: off\n",
}

// Settings are the keys of the settings map that rules can read, with their kind.
var Settings = map[string]config.Kind{
	"module-prefixes": config.Strings,
}
