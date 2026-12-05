package conformance

import "strings"

func nativeCase(linter, name, category, settings, src string) gen {
	src = strings.ReplaceAll(strings.Replace(src, "type T", "// T is a struct.\ntype T", 1), "~", "`")
	cfg := "version: \"2\"\nlinters:\n  default: none\n  enable: [" + linter + "]\n  settings:\n" + indentLines(settings) + "  exclusions:\n    generated: disable\n"
	g := golangci(linter+"/"+name, category, linter+" native read-through", "", "setting "+name, ".golangci.yml", cfg, "a.go", "package m\n\n"+src)
	return g
}

const tagliatelleSrc = "type T struct {\n\tUserName string ~json:\"user_name\"~\n\tOkName   string ~json:\"okName\"~\n\tYAMLKey  string ~yaml:\"yaml_key\"~\n\tHdr      string ~header:\"x-request-id\"~\n\tSkip     int    ~json:\"-\"~\n\tEmb      int    ~json:\"emb,omitempty\"~\n\tInl      int    ~json:\"inl,inline\"~\n\tXML      string ~xml:\"a:b\"~\n\tNoTag    string\n}\n"

const tagliatelleExtSrc = "type T struct {\n\tAPIKey string ~json:\"api_key\"~\n\tHTTPURL string ~json:\"HttpUrl\"~\n\tOther  string ~json:\"other_thing\"~\n}\n"

const tagliatelleOverrideSrc = "type T struct {\n\tUserName string ~json:\"user_name\"~\n}\n"

func tagliatelleGroupOrder(name, summary, issues string) gen {
	cfg := "version: \"2\"\nlinters:\n  default: none\n  enable: [tagliatelle]\n  settings:\n    tagliatelle:\n      case:\n        extended-rules:\n          yaml:\n            case: snake\n" + issues
	return golangci("tagliatelle/"+name, Finding, "tagliatelle native read-through", "", summary, ".golangci.yml", cfg, "a.go", "package m\n\ntype T struct {\n\tUserID string `json:\"user_id\" yaml:\"userId\"`\n}\n")
}

func indentLines(settings string) string {
	var b strings.Builder
	for _, l := range strings.SplitAfter(settings, "\n") {
		if l != "" {
			b.WriteString("  " + l)
		}
	}
	return b.String()
}

func tagliatelleScenarios() []gen {
	type settingCase struct {
		name, settings string
	}
	settings := []settingCase{
		{"default", "  tagliatelle: {}\n"},
		{"null", "  tagliatelle:\n"},
		{"rules-snake-json", "  tagliatelle:\n    case:\n      rules:\n        json: snake\n"},
		{"rules-pascal-yaml", "  tagliatelle:\n    case:\n      rules:\n        yaml: pascal\n"},
		{"rules-kebab-custom", "  tagliatelle:\n    case:\n      rules:\n        yaml: kebab\n        xml: upper\n"},
		{"rules-header-off", "  tagliatelle:\n    case:\n      rules:\n        header: lower\n"},
		{"rules-empty-map", "  tagliatelle:\n    case:\n      rules: {}\n"},
		{"use-field-name", "  tagliatelle:\n    case:\n      use-field-name: true\n"},
		{"ignored-fields", "  tagliatelle:\n    case:\n      ignored-fields: [UserName]\n"},
		{"unsupported-case", "  tagliatelle:\n    case:\n      rules:\n        json: nosuchcase\n"},
		{"extended-pascal", "  tagliatelle:\n    case:\n      extended-rules:\n        json:\n          case: pascal\n          extra-initialisms: true\n"},
		{"extended-initialism-override", "  tagliatelle:\n    case:\n      extended-rules:\n        json:\n          case: camel\n          initialism-overrides:\n            url: true\n            api: false\n"},
		{"extended-unsupported", "  tagliatelle:\n    case:\n      extended-rules:\n        json:\n          case: bogus\n"},
		{"extended-and-rules-same-key", "  tagliatelle:\n    case:\n      rules:\n        json: snake\n      extended-rules:\n        json:\n          case: pascal\n"},
		{"extended-goSnake", "  tagliatelle:\n    case:\n      extended-rules:\n        json:\n          case: goSnake\n          extra-initialisms: true\n"},
		{"override-ignore", "  tagliatelle:\n    case:\n      overrides:\n        - pkg: m\n          ignore: true\n"},
		{"override-rules", "  tagliatelle:\n    case:\n      overrides:\n        - pkg: m\n          rules:\n            json: snake\n"},
		{"override-other-pkg", "  tagliatelle:\n    case:\n      overrides:\n        - pkg: other/pkg\n          ignore: true\n"},
		{"override-ignored-fields", "  tagliatelle:\n    case:\n      overrides:\n        - pkg: m\n          ignored-fields: [UserName]\n"},
	}
	var out []gen
	for _, s := range settings {
		src := tagliatelleSrc
		if strings.HasPrefix(s.name, "extended") {
			src = tagliatelleExtSrc
		}
		if strings.HasPrefix(s.name, "override") {
			src = tagliatelleOverrideSrc
		}
		category := Finding
		if s.name == "override-ignore" || s.name == "override-ignored-fields" || s.name == "override-rules" {
			category = Success
		}
		out = append(out, nativeCase("tagliatelle", s.name, category, s.settings, src))
	}
	out = append(out,
		nativeCase("tagliatelle", "clean-camel", Success, "  tagliatelle: {}\n", "type T struct {\n\tUserName string ~json:\"userName\"~\n\tOK string ~json:\"ok,omitempty\"~\n}\n"),
		nativeCase("tagliatelle", "clean-default-rules", Success, "  tagliatelle: {}\n", "type T struct {\n\tOkName string\n}\n"),
		tagliatelleGroupOrder("extended-before-simple", "one tag breaking an extended rule and a simple rule: the extended rule's finding is kept", ""),
		tagliatelleGroupOrder("extended-before-simple-no-uniq", "one tag breaking an extended rule and a simple rule, uniq-by-line off: the extended rule's finding comes first", "issues:\n  uniq-by-line: false\n"),
		nativeCase("tagliatelle", "no-struct-fields", Success, "  tagliatelle: {}\n", "type T struct{}\n"),
	)
	return out
}
