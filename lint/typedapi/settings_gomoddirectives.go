package typedapi

// GomoddirectivesSettings are the linters.settings.gomoddirectives keys of golangci-lint that the hosted gomoddirectives reads.
type GomoddirectivesSettings struct {
	ReplaceLocal              bool     `json:"replace-local"`
	ReplaceAllowList          []string `json:"replace-allow-list"`
	ReplaceAllowAll           bool     `json:"replace-allow-all"`
	RetractAllowNoExplanation bool     `json:"retract-allow-no-explanation"`
	ExcludeForbidden          bool     `json:"exclude-forbidden"`
	IgnoreForbidden           bool     `json:"ignore-forbidden"`
	ToolchainForbidden        bool     `json:"toolchain-forbidden"`
	ToolchainPattern          string   `json:"toolchain-pattern"`
	ToolForbidden             bool     `json:"tool-forbidden"`
	GoDebugForbidden          bool     `json:"go-debug-forbidden"`
	GoVersionPattern          string   `json:"go-version-pattern"`
	CheckModulePath           bool     `json:"check-module-path"`
}
