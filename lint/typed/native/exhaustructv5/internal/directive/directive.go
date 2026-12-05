// Package directive reads the exhaustruct comment directives of a file, line by line.
package directive

import (
	"errors"
	"slices"
	"strings"
)

var (
	errEmptyDirective      = errors.New("empty directive")
	errUnknownDirective    = errors.New("unknown directive")
	errDuplicateDirectives = errors.New("duplicate directives")
	errDirectiveAfterSpace = errors.New("directive after a space is not read")
)

type namedError struct {
	reason    error
	directive Directive
}

func (e namedError) Error() string {
	return e.reason.Error() + " (directive=" + string(e.directive) + ")"
}

func (e namedError) Unwrap() error { return e.reason }

// Directive is one exhaustruct directive name.
type Directive string

const (
	// Ignore skips a type or a literal.
	Ignore Directive = "ignore"

	// Enforce checks a type, literal or field the mode would skip.
	Enforce Directive = "enforce"

	// Optional marks a type's fields or one field as not required.
	Optional Directive = "optional"
)

// IsValid reports whether d is a known directive.
func (d Directive) IsValid() bool {
	switch d {
	case Ignore, Enforce, Optional:
		return true

	default:
		return false
	}
}

// Directives are the directives of one line.
type Directives []Directive

// Contains reports whether ds holds d.
func (ds Directives) Contains(d Directive) bool {
	return slices.Contains(ds, d)
}

// Optionality is what a field's directives say about requiring it.
type Optionality struct {
	Optional bool
	Enforced bool
}

// Optionality projects ds onto what field metadata reads.
func (ds Directives) Optionality() Optionality {
	return Optionality{
		Optional: ds.Contains(Optional),
		Enforced: ds.Contains(Enforce),
	}
}

const directivePrefix = "exhaustruct:"

func commentBody(text string) string {
	if body, ok := strings.CutPrefix(text, "//"); ok {
		return body
	}

	if body, ok := strings.CutPrefix(text, "/*"); ok {
		return strings.TrimSuffix(body, "*/")
	}

	return text
}

const prosePrefix = " \t\n"

// Parse reads the directives of a comment and the errors to report about them.
func Parse(text string) (found bool, result Directives, errs []error) {
	text, found = strings.CutPrefix(commentBody(text), directivePrefix)
	if !found {
		return false, nil, nil
	}

	list, prose := text, ""
	if idx := strings.IndexAny(text, prosePrefix); idx >= 0 {
		list, prose = text[:idx], text[idx:]
	}

	if list == "" {
		return true, nil, []error{errEmptyDirective}
	}

	result, errs = parseParts(list)

	if len(result) == 0 {
		result = nil

		if len(errs) == 0 {
			errs = append(errs, errEmptyDirective)
		}
	}

	if strings.HasSuffix(list, ",") {
		if word := Directive(firstWord(prose)); word.IsValid() {
			errs = append(errs, namedError{errDirectiveAfterSpace, word})
		}
	}

	return true, result, errs
}

func firstWord(prose string) string {
	prose = strings.TrimLeft(prose, prosePrefix)

	if idx := strings.IndexAny(prose, prosePrefix+","); idx >= 0 {
		return prose[:idx]
	}

	return prose
}

func parseParts(text string) (Directives, []error) {
	parts := strings.Split(text, ",")

	var (
		result  = make(Directives, 0, len(parts))
		errs    []error
		hasDups bool
	)

	for _, part := range parts {

		if part == "" {
			continue
		}

		d := Directive(part)

		if !d.IsValid() {
			errs = append(errs, namedError{errUnknownDirective, d})

			continue
		}

		if slices.Contains(result, d) {
			hasDups = true

			continue
		}

		result = append(result, d)
	}

	if hasDups {
		errs = append(errs, errDuplicateDirectives)
	}

	return result, errs
}
