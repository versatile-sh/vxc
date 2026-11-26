package shallow

import (
	"path"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// AssumedName is the package name goimports assumes for an import path: the last element, the element before a vN
// suffix, without a go- prefix and cut at the first character that cannot be in an identifier.
func AssumedName(importPath string) string {
	base := path.Base(importPath)
	if strings.HasPrefix(base, "v") {
		if _, err := strconv.Atoi(base[1:]); err == nil {
			if dir := path.Dir(importPath); dir != "." {
				base = path.Base(dir)
			}
		}
	}
	base = strings.TrimPrefix(base, "go-")
	if i := strings.IndexFunc(base, notIdentifier); i >= 0 {
		base = base[:i]
	}
	return base
}

func notIdentifier(ch rune) bool {
	return !identifierRune(ch)
}

func identifierRune(ch rune) bool {
	return 'a' <= ch && ch <= 'z' || 'A' <= ch && ch <= 'Z' || '0' <= ch && ch <= '9' || ch == '_' || ch >= utf8.RuneSelf && (unicode.IsLetter(ch) || unicode.IsDigit(ch))
}

// Qualifier is the name the file writes before a selector of the import: its alias, else AssumedName of its path;
// empty for a blank or dot import.
func (i Import) Qualifier() string {
	switch string(i.Name) {
	case "_", ".":
		return ""
	case "":
		return AssumedName(i.Path)
	}
	return string(i.Name)
}

// Dot reports whether the import is a dot import.
func (i Import) Dot() bool { return len(i.Name) == 1 && i.Name[0] == '.' }
