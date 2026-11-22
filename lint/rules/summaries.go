package rules

// Summaries gives every rule the first sentence of its doc comment, the text SARIF and the docs site show for it;
// a test keeps each one equal to the doc comment of the rule's type.
var Summaries = map[string]string{
	"adr-ref":       "Reports design-record ids and record-folder paths in comments and string literals, tests included.",
	"clock-seam":    "Reports time.Now, time.Since and time.Until, as calls or function values, outside app/, cmd/, main packages, tests and clock packages.",
	"deny-import":   "Reports imports that a list of the shared depguard config denies for the file.",
	"doc-comment":   "Reports missing, long or misplaced doc comments and every inline, trailing or block comment.",
	"env-root":      "Reports os.Getenv, os.LookupEnv and os.Environ used outside app/, cmd/, main packages, tests and test kits.",
	"forbid-call":   "Reports uses of fmt.Print*, context.Background and context.TODO outside app/, cmd/ and main.go, test files included unless `tests: false`.",
	"layout":        "Reports folders outside the port/core/service/app layout and imports that point against the layers.",
	"no-init":       "Reports every package-level func init() with no receiver, in test files too, as golangci-lint does.",
	"nolint-unused": "Reports a //nolint directive that silences nothing for a rule that ran on the file.",
}

// HelpURI returns the page of a rule on the documentation site.
func HelpURI(rule string) string {
	return "https://vxc.versatile.sh/docs/guide/linter/rules/" + rule
}
