package typedapi

// WslV5Settings are the linters.settings.wsl_v5 keys of golangci-lint 2.15.0 that the hosted wsl_v5 reads; nil values
// keep the defaults of golangci-lint.
type WslV5Settings struct {
	AllowFirstInBlock   *LooseBool   `json:"allow-first-in-block"`
	AllowWholeBlock     *LooseBool   `json:"allow-whole-block"`
	BranchMaxLines      *LooseInt    `json:"branch-max-lines"`
	CaseMaxLines        *LooseInt    `json:"case-max-lines"`
	CuddleMaxStatements *LooseInt    `json:"cuddle-max-statements"`
	Default             string       `json:"default"`
	Disable             LooseStrings `json:"disable"`
	Enable              LooseStrings `json:"enable"`
}
