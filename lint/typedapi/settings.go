package typedapi

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/versatile-sh/vxc/lint/rules/slogstyle/options"
)

// ErrcheckSettings are the linters.settings.errcheck keys of golangci-lint that the hosted errcheck reads.
type ErrcheckSettings struct {
	CheckTypeAssertions      bool     `json:"check-type-assertions"`
	CheckBlank               bool     `json:"check-blank"`
	DisableDefaultExclusions bool     `json:"disable-default-exclusions"`
	ExcludeFunctions         []string `json:"exclude-functions"`
	Verbose                  bool     `json:"verbose"`
}

// UnusedSettings are the linters.settings.unused keys of golangci-lint that the hosted unused reads; nil keeps the default.
type UnusedSettings struct {
	FieldWritesAreUses     *bool `json:"field-writes-are-uses"`
	PostStatementsAreReads bool  `json:"post-statements-are-reads"`
	ExportedFieldsAreUsed  *bool `json:"exported-fields-are-used"`
	ParametersAreUsed      *bool `json:"parameters-are-used"`
	LocalVariablesAreUsed  *bool `json:"local-variables-are-used"`
	GeneratedIsUsed        *bool `json:"generated-is-used"`
}

// BodycloseSettings are the linters.settings.bodyclose keys of golangci-lint that the hosted bodyclose reads.
type BodycloseSettings struct {
	CheckConsumption bool `json:"check-consumption"`
}

// IneffassignSettings are the linters.settings.ineffassign keys of golangci-lint that the hosted ineffassign reads.
type IneffassignSettings struct {
	CheckEscapingErrors bool `json:"check-escaping-errors"`
}

// UnconvertSettings are the linters.settings.unconvert keys of golangci-lint that the hosted unconvert reads.
type UnconvertSettings struct {
	FastMath bool `json:"fast-math"`
	Safe     bool `json:"safe"`
}

// UnparamSettings are the linters.settings.unparam keys of golangci-lint that the hosted unparam reads.
type UnparamSettings struct {
	CheckExported bool `json:"check-exported"`
}

// MisspellWord is one extra-words entry of linters.settings.misspell.
type MisspellWord struct {
	Typo       string `json:"typo"`
	Correction string `json:"correction"`
}

// MisspellSettings are the linters.settings.misspell keys of golangci-lint that the hosted misspell reads.
type MisspellSettings struct {
	Mode        string         `json:"mode"`
	Locale      string         `json:"locale"`
	ExtraWords  []MisspellWord `json:"extra-words"`
	IgnoreRules []string       `json:"ignore-rules"`
}

// StaticcheckSettings are the linters.settings.staticcheck keys of golangci-lint that replace a staticcheck.conf file.
type StaticcheckSettings struct {
	Checks                  []string `json:"checks"`
	Initialisms             []string `json:"initialisms"`
	DotImportWhitelist      []string `json:"dot-import-whitelist"`
	HTTPStatusCodeWhitelist []string `json:"http-status-code-whitelist"`
}

var settingsCheck = map[string]func(map[string]any) error{
	"bodyclose": func(m map[string]any) error { _, err := DecodeSettings[BodycloseSettings]("bodyclose", m); return err },
	"copyloopvar": func(m map[string]any) error {
		_, err := DecodeSettings[CopyloopvarSettings]("copyloopvar", m)
		return err
	},
	"errcheck":     func(m map[string]any) error { _, err := DecodeSettings[ErrcheckSettings]("errcheck", m); return err },
	"errorlint":    func(m map[string]any) error { _, err := DecodeSettings[ErrorlintSettings]("errorlint", m); return err },
	"forbidigo":    func(m map[string]any) error { _, err := DecodeSettings[ForbidigoSettings]("forbidigo", m); return err },
	"gocritic":     func(m map[string]any) error { _, err := DecodeSettings[GocriticSettings]("gocritic", m); return err },
	"gosec":        func(m map[string]any) error { _, err := DecodeSettings[GosecSettings]("gosec", m); return err },
	"gosmopolitan": func(m map[string]any) error { _, err := DecodeGosmopolitan(m); return err },
	"ineffassign": func(m map[string]any) error {
		_, err := DecodeSettings[IneffassignSettings]("ineffassign", m)
		return err
	},
	"misspell":  func(m map[string]any) error { _, err := DecodeSettings[MisspellSettings]("misspell", m); return err },
	"modernize": func(m map[string]any) error { _, err := DecodeSettings[ModernizeSettings]("modernize", m); return err },
	"nakedret":  func(m map[string]any) error { _, err := DecodeSettings[NakedretSettings]("nakedret", m); return err },
	"revive":    func(m map[string]any) error { _, err := DecodeSettings[ReviveSettings]("revive", m); return err },
	"sloglint":  func(m map[string]any) error { _, err := options.Decode(m); return err },
	"unconvert": func(m map[string]any) error { _, err := DecodeSettings[UnconvertSettings]("unconvert", m); return err },
	"unparam":   func(m map[string]any) error { _, err := DecodeSettings[UnparamSettings]("unparam", m); return err },
	"unused":    func(m map[string]any) error { _, err := DecodeSettings[UnusedSettings]("unused", m); return err },
	"usestdlibvars": func(m map[string]any) error {
		_, err := DecodeSettings[UsestdlibvarsSettings]("usestdlibvars", m)
		return err
	},
	"whitespace": func(m map[string]any) error {
		_, err := DecodeSettings[WhitespaceSettings]("whitespace", m)
		return err
	},
}

// DecodeSettings reads the settings of the hosted analyzer name into S, refusing a key S does not declare.
func DecodeSettings[S any](name string, m map[string]any) (S, error) {
	var s S
	raw, err := json.Marshal(m)
	if err == nil {
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		err = dec.Decode(&s)
	}
	if err != nil {
		return s, fmt.Errorf("%s settings: %w", name, err)
	}
	return s, nil
}

// TakesSettings reports whether the hosted analyzer name reads settings.
func TakesSettings(name string) bool {
	_, ok := settingsCheck[name]
	return ok
}

// CheckSettings validates the settings of the hosted analyzer name as the engine will read them.
func CheckSettings(name string, m map[string]any) error {
	check, ok := settingsCheck[name]
	if !ok {
		return fmt.Errorf("typed analyzer %s takes no settings", name)
	}
	return check(m)
}

// Hosted returns the golangci-lint linters the typed engine hosts under their own names, in order.
func Hosted() []string {
	return append([]string(nil), hosted...)
}
