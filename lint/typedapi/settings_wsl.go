package typedapi

// WslSettings are the linters.settings.wsl keys of the hosted wsl (v4, deprecated); nil bools default to true, and an
// empty list keeps its default.
type WslSettings struct {
	AllowAssignAndAnything       LooseBool    `json:"allow-assign-and-anything"`
	AllowAssignAndCall           *LooseBool   `json:"allow-assign-and-call"`
	AllowCuddleDeclarations      LooseBool    `json:"allow-cuddle-declarations"`
	AllowCuddleWithCalls         LooseStrings `json:"allow-cuddle-with-calls"`
	AllowCuddleWithRHS           LooseStrings `json:"allow-cuddle-with-rhs"`
	AllowCuddleUsedInBlock       LooseBool    `json:"allow-cuddle-used-in-block"`
	AllowMultilineAssign         *LooseBool   `json:"allow-multiline-assign"`
	AllowSeparatedLeadingComment LooseBool    `json:"allow-separated-leading-comment"`
	AllowTrailingComment         LooseBool    `json:"allow-trailing-comment"`
	ErrorVariableNames           LooseStrings `json:"error-variable-names"`
	ForceCaseTrailingWhitespace  LooseInt     `json:"force-case-trailing-whitespace"`
	ForceErrCuddling             LooseBool    `json:"force-err-cuddling"`
	ForceShortDeclCuddling       LooseBool    `json:"force-short-decl-cuddling"`
	StrictAppend                 *LooseBool   `json:"strict-append"`
}
