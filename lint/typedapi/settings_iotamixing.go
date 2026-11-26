package typedapi

// IotamixingSettings are the linters.settings.iotamixing keys of golangci-lint that the hosted iotamixing reads.
type IotamixingSettings struct {
	ReportIndividual bool `json:"report-individual"`
}
