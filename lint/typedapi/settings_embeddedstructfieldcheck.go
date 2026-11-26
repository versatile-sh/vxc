package typedapi

// EmbeddedstructfieldcheckSettings are the linters.settings.embeddedstructfieldcheck keys of golangci-lint that the
// hosted embeddedstructfieldcheck reads; empty-line defaults to true.
type EmbeddedstructfieldcheckSettings struct {
	ForbidMutex bool  `json:"forbid-mutex"`
	EmptyLine   *bool `json:"empty-line"`
}
