package typedapi

// ImportasSettings are the linters.settings.importas keys of golangci-lint that the hosted importas reads.
type ImportasSettings struct {
	NoUnaliased    bool            `json:"no-unaliased"`
	NoExtraAliases bool            `json:"no-extra-aliases"`
	Alias          []ImportasAlias `json:"alias"`
}

// ImportasAlias is one entry of importas' alias list: a package path pattern and the alias it must use.
type ImportasAlias struct {
	Pkg   string `json:"pkg"`
	Alias string `json:"alias"`
}
