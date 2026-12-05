package typedapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"sync"

	"github.com/mitchellh/mapstructure"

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

var settingsCheck = sync.OnceValue(func() map[string]func(map[string]any) error {
	return map[string]func(map[string]any) error{
		"asasalint": func(m map[string]any) error {
			_, err := DecodeSettings[AsasalintSettings]("asasalint", m)
			return err
		},
		"bidichk": func(m map[string]any) error {
			_, err := DecodeSettings[BidichkSettings]("bidichk", m)
			return err
		},
		"bodyclose": func(m map[string]any) error { _, err := DecodeSettings[BodycloseSettings]("bodyclose", m); return err },
		"copyloopvar": func(m map[string]any) error {
			_, err := DecodeSettings[CopyloopvarSettings]("copyloopvar", m)
			return err
		},
		"dupl": func(m map[string]any) error {
			_, err := DecodeSettings[DuplSettings]("dupl", m)
			return err
		},
		"errcheck": func(m map[string]any) error { _, err := DecodeSettings[ErrcheckSettings]("errcheck", m); return err },
		"errchkjson": func(m map[string]any) error {
			_, err := DecodeSettings[ErrchkjsonSettings]("errchkjson", m)
			return err
		},
		"errorlint": func(m map[string]any) error { _, err := DecodeSettings[ErrorlintSettings]("errorlint", m); return err },
		"exhaustive": func(m map[string]any) error {
			_, err := DecodeSettings[ExhaustiveSettings]("exhaustive", m)
			return err
		},
		"fatcontext": func(m map[string]any) error {
			_, err := DecodeSettings[FatcontextSettings]("fatcontext", m)
			return err
		},
		"forbidigo": func(m map[string]any) error { _, err := DecodeSettings[ForbidigoSettings]("forbidigo", m); return err },
		"goconst": func(m map[string]any) error {
			_, err := DecodeSettings[GoconstSettings]("goconst", m)
			return err
		},
		"gocritic": func(m map[string]any) error { _, err := DecodeSettings[GocriticSettings]("gocritic", m); return err },
		"gocyclo": func(m map[string]any) error {
			_, err := DecodeSettings[GocycloSettings]("gocyclo", m)
			return err
		},
		"godot": func(m map[string]any) error {
			_, err := DecodeSettings[GodotSettings]("godot", m)
			return err
		},
		"gomoddirectives": func(m map[string]any) error {
			_, err := DecodeLoose[GomoddirectivesSettings]("gomoddirectives", m)
			return err
		},
		"gomodguard": func(m map[string]any) error { _, err := DecodeLoose[GomodguardSettings]("gomodguard", m); return err },
		"gomodguard_v2": func(m map[string]any) error {
			_, err := DecodeLoose[GomodguardV2Settings]("gomodguard_v2", m)
			return err
		},
		"gosec":        func(m map[string]any) error { _, err := DecodeSettings[GosecSettings]("gosec", m); return err },
		"gosmopolitan": func(m map[string]any) error { _, err := DecodeGosmopolitan(m); return err },
		"importas": func(m map[string]any) error {
			_, err := DecodeSettings[ImportasSettings]("importas", m)
			return err
		},
		"makezero": func(m map[string]any) error {
			_, err := DecodeSettings[MakezeroSettings]("makezero", m)
			return err
		},
		"ineffassign": func(m map[string]any) error {
			_, err := DecodeSettings[IneffassignSettings]("ineffassign", m)
			return err
		},
		"misspell":  func(m map[string]any) error { _, err := DecodeSettings[MisspellSettings]("misspell", m); return err },
		"modernize": func(m map[string]any) error { _, err := DecodeSettings[ModernizeSettings]("modernize", m); return err },
		"nakedret":  func(m map[string]any) error { _, err := DecodeSettings[NakedretSettings]("nakedret", m); return err },
		"nilnil": func(m map[string]any) error {
			_, err := DecodeSettings[NilnilSettings]("nilnil", m)
			return err
		},
		"perfsprint": func(m map[string]any) error {
			_, err := DecodeSettings[PerfsprintSettings]("perfsprint", m)
			return err
		},
		"prealloc": func(m map[string]any) error {
			_, err := DecodeSettings[PreallocSettings]("prealloc", m)
			return err
		},
		"predeclared": func(m map[string]any) error {
			_, err := DecodeSettings[PredeclaredSettings]("predeclared", m)
			return err
		},
		"reassign": func(m map[string]any) error {
			_, err := DecodeSettings[ReassignSettings]("reassign", m)
			return err
		},
		"revive": func(m map[string]any) error { _, err := DecodeSettings[ReviveSettings]("revive", m); return err },
		"rowserrcheck": func(m map[string]any) error {
			_, err := DecodeSettings[RowserrcheckSettings]("rowserrcheck", m)
			return err
		},
		"testifylint": func(m map[string]any) error {
			_, err := DecodeSettings[TestifylintSettings]("testifylint", m)
			return err
		},
		"thelper": func(m map[string]any) error {
			_, err := DecodeSettings[ThelperSettings]("thelper", m)
			return err
		},
		"sloglint":  func(m map[string]any) error { _, err := options.Decode(m); return err },
		"unconvert": func(m map[string]any) error { _, err := DecodeSettings[UnconvertSettings]("unconvert", m); return err },
		"unparam":   func(m map[string]any) error { _, err := DecodeSettings[UnparamSettings]("unparam", m); return err },
		"unused":    func(m map[string]any) error { _, err := DecodeSettings[UnusedSettings]("unused", m); return err },
		"usestdlibvars": func(m map[string]any) error {
			_, err := DecodeSettings[UsestdlibvarsSettings]("usestdlibvars", m)
			return err
		},
		"usetesting": func(m map[string]any) error {
			_, err := DecodeSettings[UsetestingSettings]("usetesting", m)
			return err
		},
		"whitespace": func(m map[string]any) error {
			_, err := DecodeSettings[WhitespaceSettings]("whitespace", m)
			return err
		},
		"gochecksumtype": func(m map[string]any) error { _, err := DecodeGochecksumtype(m); return err },
		"loggercheck":    func(m map[string]any) error { _, err := DecodeLoggercheck(m); return err },
		"promlinter":     func(m map[string]any) error { _, err := DecodePromlinter(m); return err },
		"spancheck":      func(m map[string]any) error { _, err := DecodeSpancheck(m); return err },
		"ireturn": func(m map[string]any) error {
			_, err := DecodeSettings[IreturnSettings]("ireturn", m)
			return err
		},
		"mnd": func(m map[string]any) error {
			_, err := DecodeSettings[MndSettings]("mnd", m)
			return err
		},
		"paralleltest": func(m map[string]any) error {
			_, err := DecodeSettings[ParalleltestSettings]("paralleltest", m)
			return err
		},
		"tagliatelle": func(m map[string]any) error {
			_, err := DecodeSettings[TagliatelleSettings]("tagliatelle", m)
			return err
		},
		"musttag": func(m map[string]any) error {
			_, err := DecodeMusttag(m)
			return err
		},
		"varnamelen": func(m map[string]any) error {
			_, err := DecodeSettings[VarnamelenSettings]("varnamelen", m)
			return err
		},
		"decorder": func(m map[string]any) error {
			_, err := DecodeSettings[DecorderSettings]("decorder", m)
			return err
		},
		"dupword": func(m map[string]any) error {
			_, err := DecodeSettings[DupwordSettings]("dupword", m)
			return err
		},
		"ginkgolinter": func(m map[string]any) error {
			_, err := DecodeSettings[GinkgolinterSettings]("ginkgolinter", m)
			return err
		},
		"inamedparam": func(m map[string]any) error {
			_, err := DecodeSettings[InamedparamSettings]("inamedparam", m)
			return err
		},
		"cyclop": func(m map[string]any) error {
			_, err := DecodeSettings[CyclopSettings]("cyclop", m)
			return err
		},
		"funlen": func(m map[string]any) error {
			_, err := DecodeSettings[FunlenSettings]("funlen", m)
			return err
		},
		"gocognit": func(m map[string]any) error {
			_, err := DecodeSettings[GocognitSettings]("gocognit", m)
			return err
		},
		"interfacebloat": func(m map[string]any) error {
			_, err := DecodeSettings[InterfacebloatSettings]("interfacebloat", m)
			return err
		},
		"maintidx": func(m map[string]any) error {
			_, err := DecodeSettings[MaintidxSettings]("maintidx", m)
			return err
		},
		"nestif": func(m map[string]any) error {
			_, err := DecodeSettings[NestifSettings]("nestif", m)
			return err
		},
		"godoclint": func(m map[string]any) error {
			s, err := DecodeSettings[GodoclintSettings]("godoclint", m)
			if err != nil {
				return err
			}
			return s.Check()
		},
		"iotamixing": func(m map[string]any) error {
			_, err := DecodeSettings[IotamixingSettings]("iotamixing", m)
			return err
		},
		"testpackage": func(m map[string]any) error {
			_, err := DecodeSettings[TestpackageSettings]("testpackage", m)
			return err
		},
		"exhaustruct": func(m map[string]any) error {
			_, err := DecodeSettings[ExhaustructSettings]("exhaustruct", m)
			return err
		},
		"exhaustruct_v5": func(m map[string]any) error {
			_, err := DecodeSettings[ExhaustructV5Settings]("exhaustruct_v5", m)
			return err
		},
		"funcorder": func(m map[string]any) error {
			_, err := DecodeSettings[FuncorderSettings]("funcorder", m)
			return err
		},
		"godox": func(m map[string]any) error {
			_, err := DecodeSettings[GodoxSettings]("godox", m)
			return err
		},
		"nlreturn": func(m map[string]any) error {
			_, err := DecodeSettings[NlreturnSettings]("nlreturn", m)
			return err
		},
		"tagalign": func(m map[string]any) error {
			_, err := DecodeSettings[TagalignSettings]("tagalign", m)
			return err
		},
		"wrapcheck": func(m map[string]any) error { _, err := DecodeSettings[WrapcheckSettings]("wrapcheck", m); return err },
		"wsl_v5": func(m map[string]any) error {
			_, err := DecodeSettings[WslV5Settings]("wsl_v5", m)
			return err
		},
		"wsl": func(m map[string]any) error {
			_, err := DecodeSettings[WslSettings]("wsl", m)
			return err
		},
		"canonicalheader": func(m map[string]any) error {
			_, err := DecodeCanonicalheader(m)
			return err
		},
		"embeddedstructfieldcheck": func(m map[string]any) error {
			_, err := DecodeSettings[EmbeddedstructfieldcheckSettings]("embeddedstructfieldcheck", m)
			return err
		},
		"protogetter": func(m map[string]any) error {
			_, err := DecodeSettings[ProtogetterSettings]("protogetter", m)
			return err
		},
		"recvcheck": func(m map[string]any) error {
			_, err := DecodeSettings[RecvcheckSettings]("recvcheck", m)
			return err
		},
		"unqueryvet": func(m map[string]any) error {
			_, err := DecodeSettings[UnqueryvetSettings]("unqueryvet", m)
			return err
		},
		"iface": func(m map[string]any) error { _, err := DecodeIface(m); return err },
	}
})

// TypeError is a linters.settings value of the wrong type, worded as golangci-lint's config loader words it.
type TypeError struct {
	Messages []string
}

// Error joins the messages.
func (e *TypeError) Error() string { return strings.Join(e.Messages, "; ") }

// UnknownKeyError is a linters.settings key the hosted analyzer does not declare; golangci-lint runs the linter without it.
type UnknownKeyError struct {
	Message string
	// Path is the key below the analyzer's settings, its parents joined by dots (forbid[0].message).
	Path string
}

// Error returns the message.
func (e *UnknownKeyError) Error() string { return e.Message }

var quoted = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`'([^']*)'`) })

// DecodeSettings reads the settings of the hosted analyzer name into S as golangci-lint does, refusing a key S does not
// declare; a value of the wrong type is a *TypeError.
func DecodeSettings[S any](name string, m map[string]any) (S, error) {
	var s S
	if raw, err := json.Marshal(m); err == nil {
		var norm map[string]any
		if json.Unmarshal(raw, &norm) == nil {
			m = norm
		}
	}
	m = withoutEmptyMaps(m)
	dec, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
		WeaklyTypedInput: true,
		ErrorUnused:      true,
		TagName:          "json",
		DecodeHook:       unmarshalerHook,
		Result:           &s,
	})
	if err == nil {
		err = dec.Decode(m)
	}
	if err == nil {
		return s, nil
	}
	te := &TypeError{}
	var me *mapstructure.Error
	if !errors.As(err, &me) {
		return s, fmt.Errorf("%s settings: %w", name, err)
	}
	for _, msg := range me.Errors {
		if at, keys, ok := strings.Cut(msg, "has invalid keys: "); ok {
			key := strings.Split(keys, ", ")[0]
			return s, &UnknownKeyError{Message: fmt.Sprintf("%s settings: json: unknown field %q", name, key), Path: keyPath(strings.Trim(strings.TrimSpace(at), "'"), key)}
		}
		if loc := quoted().FindStringSubmatchIndex(msg); loc != nil {
			msg = msg[:loc[2]] + "linters.settings." + name + "." + msg[loc[2]:]
		}
		te.Messages = append(te.Messages, msg)
	}
	return s, te
}

func withoutEmptyMaps(m map[string]any) map[string]any {
	out := make(map[string]any, len(m))
	for k, v := range m {
		if e, ok := v.(map[string]any); ok && len(e) == 0 {
			continue
		}
		out[k] = v
	}
	return out
}

// TakesSettings reports whether the hosted analyzer name reads settings.
func TakesSettings(name string) bool {
	_, ok := settingsCheck()[name]
	return ok
}

// CheckSettings validates the settings of the hosted analyzer name as the engine will read them.
func CheckSettings(name string, m map[string]any) error {
	check, ok := settingsCheck()[name]
	if !ok {
		return fmt.Errorf("typed analyzer %s takes no settings", name)
	}
	return check(m)
}

// Hosted returns the golangci-lint linters the typed engine hosts under their own names, in order.
func Hosted() []string {
	return append([]string(nil), hosted...)
}

func unmarshalerHook(_, to reflect.Type, data any) (any, error) {
	u := reflect.TypeFor[json.Unmarshaler]()
	if to.Kind() == reflect.Pointer || !reflect.PointerTo(to).Implements(u) {
		return data, nil
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return data, err
	}
	v := reflect.New(to)
	if err := v.Interface().(json.Unmarshaler).UnmarshalJSON(raw); err != nil {
		return nil, err
	}
	return v.Elem().Interface(), nil
}
