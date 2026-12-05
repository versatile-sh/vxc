package tagliatelle

import (
	"fmt"
	"maps"
	"strings"

	"github.com/ettle/strcase"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

var staticcheckInitialisms = map[string]bool{
	"AMQP": true,
	"DB":   true,
	"GID":  true,
	"LHS":  false,
	"RHS":  false,
	"RTP":  true,
	"SIP":  true,
	"TS":   true,
}

func getSimpleConverter(c string) (func(string) string, error) {
	switch c {
	case "camel":
		return strcase.ToCamel, nil
	case "pascal":
		return strcase.ToPascal, nil
	case "kebab":
		return strcase.ToKebab, nil
	case "snake":
		return strcase.ToSnake, nil
	case "goCamel":
		return strcase.ToGoCamel, nil
	case "goPascal":
		return strcase.ToGoPascal, nil
	case "goKebab":
		return strcase.ToGoKebab, nil
	case "goSnake":
		return strcase.ToGoSnake, nil
	case "upperSnake":
		return strcase.ToSNAKE, nil
	case "header":
		return toHeader, nil
	case "upper":
		return strings.ToUpper, nil
	case "lower":
		return strings.ToLower, nil
	default:
		return nil, fmt.Errorf("unsupported case: %s", c)
	}
}

func toHeader(s string) string {
	return strcase.ToCase(s, strcase.TitleCase, '-')
}

func ruleToConverter(rule typedapi.TagliatelleExtendedRule) (func(string) string, error) {
	initialismOverrides := maps.Clone(rule.InitialismOverrides)
	if rule.ExtraInitialisms {
		for k, v := range staticcheckInitialisms {
			if _, found := initialismOverrides[k]; found {
				continue
			}
			initialismOverrides[k] = v
		}
	}

	caser := strcase.NewCaser(strings.HasPrefix(rule.Case, "go"), initialismOverrides, nil)

	switch strings.ToLower(strings.TrimPrefix(rule.Case, "go")) {
	case "camel":
		return caser.ToCamel, nil
	case "pascal":
		return caser.ToPascal, nil
	case "kebab":
		return caser.ToKebab, nil
	case "snake":
		return caser.ToSnake, nil
	case "uppersnake":
		return caser.ToSNAKE, nil
	case "header":
		return func(s string) string { return caser.ToCase(s, strcase.TitleCase, '-') }, nil
	case "upper":
		return func(s string) string { return caser.ToCase(s, strcase.UpperCase, 0) }, nil
	case "lower":
		return func(s string) string { return caser.ToCase(s, strcase.LowerCase, 0) }, nil
	default:
		return nil, fmt.Errorf("unsupported case: %s", rule.Case)
	}
}
