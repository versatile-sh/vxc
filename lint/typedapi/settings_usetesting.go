package typedapi

// UsetestingSettings are the linters.settings.usetesting keys of golangci-lint that the hosted usetesting reads; nil
// keeps golangci-lint's default, true for os-create-temp, os-mkdir-temp, os-setenv and os-chdir.
type UsetestingSettings struct {
	OSCreateTemp      *bool `json:"os-create-temp"`
	OSMkdirTemp       *bool `json:"os-mkdir-temp"`
	OSSetenv          *bool `json:"os-setenv"`
	OSTempDir         bool  `json:"os-temp-dir"`
	OSChdir           *bool `json:"os-chdir"`
	ContextBackground bool  `json:"context-background"`
	ContextTodo       bool  `json:"context-todo"`
}
