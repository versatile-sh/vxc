package typedapi

// RowserrcheckSettings are the linters.settings.rowserrcheck keys of golangci-lint that the hosted rowserrcheck reads;
// database/sql is always checked.
type RowserrcheckSettings struct {
	Packages []string `json:"packages"`
}
