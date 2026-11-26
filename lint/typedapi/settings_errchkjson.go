package typedapi

// ErrchkjsonSettings are the linters.settings.errchkjson keys of golangci-lint that the hosted errchkjson reads.
type ErrchkjsonSettings struct {
	CheckErrorFreeEncoding bool `json:"check-error-free-encoding"`
	ReportNoExported       bool `json:"report-no-exported"`
}
