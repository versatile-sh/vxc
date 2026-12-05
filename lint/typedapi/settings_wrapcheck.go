package typedapi

// WrapcheckSettings are the linters.settings.wrapcheck keys of golangci-lint 2.15.0 that the native wrapcheck reads.
type WrapcheckSettings struct {
	IgnoreSigs             LooseStrings `json:"ignore-sigs"`
	ExtraIgnoreSigs        LooseStrings `json:"extra-ignore-sigs"`
	IgnoreSigRegexps       LooseStrings `json:"ignore-sig-regexps"`
	IgnorePackageGlobs     LooseStrings `json:"ignore-package-globs"`
	IgnoreInterfaceRegexps LooseStrings `json:"ignore-interface-regexps"`
	ReportInternalErrors   LooseBool    `json:"report-internal-errors"`
}
