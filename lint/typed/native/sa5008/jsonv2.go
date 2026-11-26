package sa5008

import (
	"fmt"
	"go/ast"
	"go/types"
	"io"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

func validateJSONTag(pass *analysis.Pass, field *ast.Field, tag string) {
	hasTag := tag != ""
	tagOrig := tag

	if tag == "-" {
		return
	}

	anonymous := len(field.Names) == 0
	if !anonymous && !field.Names[0].IsExported() {
		if hasTag {
			report(pass, field,
				fmt.Sprintf("unexported struct field cannot have non-ignored `json:%q` tag", tag))
		}
		return
	}

	if len(tag) > 0 && !strings.HasPrefix(tag, ",") {
		n := len(tag) - len(strings.TrimLeftFunc(tag, func(r rune) bool {
			return !strings.ContainsRune(",\\'\"`", r)
		}))
		name := tag[:n]

		var err error
		if !strings.HasPrefix(tag[n:], ",") && len(name) != len(tag) {
			name, n, err = consumeTagOption(tag)
			if err != nil {
				report(pass, field, fmt.Sprintf("malformed `json` tag: %v", err))
			}
		}
		if !utf8.ValidString(name) {
			report(pass, field,
				fmt.Sprintf("invalid UTF-8 in JSON object name %q", name))
			name = string([]rune(name))
		}
		if name == "-" && tag[0] == '-' {
			report(pass, field,
				fmt.Sprintf("should encoding/json ignore this field or name it \"-\"? Either use `json:\"-\"` to ignore the field or use `json:\"'-'%s` to specify %q as the name",
					strings.TrimPrefix(strconv.Quote(tagOrig), `"-`), name))
		}
		tag = tag[n:]
	}

	var wasFormat bool
	seenOpts := make(map[string]bool)
	for len(tag) > 0 {
		if tag[0] != ',' {
			report(pass, field,
				fmt.Sprintf("malformed `json` tag: invalid character %q before next option (expecting ',')",
					tag[0]))
		} else {
			tag = tag[len(","):]
			if len(tag) == 0 {
				report(pass, field, "malformed `json` tag: invalid trailing ',' character")
				break
			}
		}

		opt, n, err := consumeTagOption(tag)
		if err != nil {
			report(pass, field, fmt.Sprintf("malformed `json` tag: %v", err))
		}
		rawOpt := tag[:n]
		tag = tag[n:]
		switch {
		case wasFormat:
			report(pass, field, "`format` tag option was not specified last")
		case strings.HasPrefix(rawOpt, "'") && strings.TrimFunc(opt, isLetterOrDigit) == "":
			report(pass, field,
				fmt.Sprintf("unnecessarily quoted appearance of `%s` tag option; specify `%s` instead", rawOpt, opt))
		}
		switch opt {
		case "case":
			if !strings.HasPrefix(tag, ":") {
				report(pass, field,
					"missing value for `case` tag option; specify `case:ignore` or `case:strict` instead")
				break
			}
			tag = tag[len(":"):]
			opt, n, err := consumeTagOption(tag)
			if err != nil {
				report(pass, field,
					fmt.Sprintf("malformed value for `case` tag option: %v", err))
				break
			}
			rawOpt := tag[:n]
			tag = tag[n:]
			if strings.HasPrefix(rawOpt, "'") {
				report(pass, field,
					fmt.Sprintf("unnecessarily quoted appearance of `case:%s` tag option; specify `case:%s` instead",
						rawOpt, opt))
			}
			switch opt {
			case "ignore":
			case "strict":
			default:
				report(pass, field,
					fmt.Sprintf("invalid appearance of unknown `case:%s` tag value", rawOpt))
			}
		case "embed", "inline":
		case "unknown":
		case "omitzero":
		case "omitempty":
		case "string":
			const msg = "invalid appearance of `string` tag option; it is only intended for fields of numeric types or pointers to those"
			terms := check.Terms(pass.TypesInfo.TypeOf(field.Type))
			if len(terms) == 0 {
				report(pass, field, msg)
				continue
			}
			for _, term := range terms {
				T := term
				if p, ok := term.(*types.Pointer); ok {
					T = p.Elem()
				}
				for _, term2 := range check.Terms(T) {
					basic, ok := term2.(*types.Basic)
					if !ok || (basic.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat|types.IsString)) == 0 {
						report(pass, field, msg)
					}
				}
			}
		case "format":
			if !strings.HasPrefix(tag, ":") {
				report(pass, field, "missing value for `format` tag option")
				break
			}
			tag = tag[len(":"):]
			_, n, err := consumeTagOption(tag)
			if err != nil {
				report(pass, field,
					fmt.Sprintf("malformed value for `format` tag option: %v", err))
				break
			}
			tag = tag[n:]
			wasFormat = true
		default:
			normOpt := strings.ReplaceAll(strings.ToLower(opt), "_", "")
			switch normOpt {
			case "case", "inline", "unknown", "omitzero", "omitempty", "string", "format":
				report(pass, field,
					fmt.Sprintf("invalid appearance of `%s` tag option; specify `%s` instead",
						opt, normOpt))
			default:
				report(pass, field,
					fmt.Sprintf("invalid appearance of unknown `%s` tag option", opt))
			}
		}

		if seenOpts[opt] {
			report(pass, field,
				fmt.Sprintf("duplicate appearance of `%s` tag option", rawOpt))
		}
		seenOpts[opt] = true
	}

	if seenOpts["inline"] && seenOpts["unknown"] {
		report(pass, field,
			"field cannot have both `inline` and `unknown` specified")
	}

}

func consumeTagOption(in string) (string, int, error) {
	i := strings.IndexByte(in, ',')
	if i < 0 {
		i = len(in)
	}

	switch r, _ := utf8.DecodeRuneInString(in); {
	case r == '_' || unicode.IsLetter(r):
		n := len(in) - len(strings.TrimLeftFunc(in, isLetterOrDigit))
		return in[:n], n, nil
	case r == '\'':
		var inEscape bool
		b := []byte{'"'}
		n := len(`'`)
		for len(in) > n {
			r, rn := utf8.DecodeRuneInString(in[n:])
			switch {
			case inEscape:
				if r == '\'' {
					b = b[:len(b)-1]
				}
				inEscape = false
			case r == '\\':
				inEscape = true
			case r == '"':
				b = append(b, '\\')
			case r == '\'':
				b = append(b, '"')
				n += len(`'`)
				out, err := strconv.Unquote(string(b))
				if err != nil {
					return in[:i], i, fmt.Errorf("invalid single-quoted string: %s", in[:n])
				}
				return out, n, nil
			}
			b = append(b, in[n:][:rn]...)
			n += rn
		}
		if n > 10 {
			n = 10
		}
		return in[:i], i, fmt.Errorf("single-quoted string not terminated: %s%s", in[:n], "...")
	case len(in) == 0:
		return in[:i], i, io.ErrUnexpectedEOF
	default:
		return in[:i], i, fmt.Errorf("invalid character %q at start of option (expecting Unicode letter or single quote)", r)
	}
}

func isLetterOrDigit(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r)
}
