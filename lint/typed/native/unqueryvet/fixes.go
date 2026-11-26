package unqueryvet

import (
	"go/token"
	"regexp"
	"strings"

	"golang.org/x/tools/go/analysis"
)

type suggestedFixGenerator struct {
	fset *token.FileSet
}

func newSuggestedFixGenerator(fset *token.FileSet) *suggestedFixGenerator {
	return &suggestedFixGenerator{
		fset: fset,
	}
}

var selectStarFixPattern = regexp.MustCompile(`(?i)(SELECT\s+)\*(\s+FROM)`)

var aliasedStarFixPattern = regexp.MustCompile(`(?i)(SELECT\s+)([A-Za-z_][A-Za-z0-9_]*)\s*\.\s*\*`)

func (sfg *suggestedFixGenerator) generateFix(
	pos token.Pos,
	end token.Pos,
	originalText string,
	violationType string,
) *analysis.SuggestedFix {
	var newText string
	var message string

	switch violationType {
	case "select_star":

		newText = selectStarFixPattern.ReplaceAllString(originalText, "${1}id, /* TODO: specify columns */ ${2}")
		message = "Replace SELECT * with explicit columns"

	case "aliased_wildcard":

		newText = aliasedStarFixPattern.ReplaceAllStringFunc(originalText, func(match string) string {

			parts := aliasedStarFixPattern.FindStringSubmatch(match)
			if len(parts) >= 3 {
				alias := parts[2]
				return parts[1] + alias + ".id, " + alias + "./* TODO: specify columns */"
			}
			return match
		})
		message = "Replace SELECT alias.* with explicit columns"

	case "sql_builder_star":

		newText = strings.Replace(originalText, `"*"`, `"id", /* TODO: specify columns */`, 1)
		message = "Replace \"*\" with explicit column names"

	case "empty_select":

		newText = strings.Replace(originalText, "Select()", `Select("id", /* TODO: specify columns */)`, 1)
		message = "Add column names to Select()"

	default:

		newText = selectStarFixPattern.ReplaceAllString(originalText, "${1}id, /* TODO: specify columns */ ${2}")
		message = "Replace SELECT * with explicit columns"
	}

	if newText == originalText {
		return nil
	}

	return &analysis.SuggestedFix{
		Message: message,
		TextEdits: []analysis.TextEdit{
			{
				Pos:     pos,
				End:     end,
				NewText: []byte(newText),
			},
		},
	}
}

func (sfg *suggestedFixGenerator) generateColumnPlaceholder() string {
	return "id, /* TODO: specify columns */"
}

func (sfg *suggestedFixGenerator) generateAliasedColumnPlaceholder(alias string) string {
	return alias + ".id, " + alias + "./* TODO: specify columns */"
}

func createDiagnosticWithFix(
	pos token.Pos,
	end token.Pos,
	message string,
	originalText string,
	violationType string,
	fset *token.FileSet,
) analysis.Diagnostic {
	diagnostic := analysis.Diagnostic{
		Pos:     pos,
		End:     end,
		Message: message,
	}

	if originalText != "" && fset != nil {
		generator := newSuggestedFixGenerator(fset)
		if fix := generator.generateFix(pos, end, originalText, violationType); fix != nil {
			diagnostic.SuggestedFixes = []analysis.SuggestedFix{*fix}
		}
	}

	return diagnostic
}
