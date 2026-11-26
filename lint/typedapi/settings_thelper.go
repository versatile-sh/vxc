package typedapi

// ThelperSettings are the linters.settings.thelper keys of golangci-lint that the hosted thelper reads, one group per
// helper parameter type.
type ThelperSettings struct {
	Test      ThelperChecks `json:"test"`
	Benchmark ThelperChecks `json:"benchmark"`
	TB        ThelperChecks `json:"tb"`
	Fuzz      ThelperChecks `json:"fuzz"`
}

// ThelperChecks are the three checks of one thelper group; nil keeps golangci-lint's default, true.
type ThelperChecks struct {
	First *bool `json:"first"`
	Name  *bool `json:"name"`
	Begin *bool `json:"begin"`
}
