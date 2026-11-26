package typedapi

// NilnilSettings are the linters.settings.nilnil keys of golangci-lint that the hosted nilnil reads; nil only-two keeps
// golangci-lint's default, true, and an empty checked-types keeps every type.
type NilnilSettings struct {
	OnlyTwo        *bool    `json:"only-two"`
	DetectOpposite bool     `json:"detect-opposite"`
	CheckedTypes   []string `json:"checked-types"`
}
