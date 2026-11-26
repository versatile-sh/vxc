package typedapi

// GodotSettings are the linters.settings.godot keys of golangci-lint that the hosted godot reads; an empty scope keeps
// golangci-lint's default, declarations, and nil period keeps its default, true.
type GodotSettings struct {
	Scope   string   `json:"scope"`
	Exclude []string `json:"exclude"`
	Period  *bool    `json:"period"`
	Capital bool     `json:"capital"`
}
