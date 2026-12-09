package gomod

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Version is a module path at a version; the version is empty for a main module or a directory replacement.
type Version struct {
	Path    string
	Version string
}

type versionError struct {
	version string
	err     error
}

func (e *versionError) Error() string {
	return fmt.Sprintf("version %q invalid: %s", e.version, e.err)
}

func (e *versionError) Unwrap() error {
	return e.err
}

type pathError struct {
	kind string
	path string
	err  error
}

func (e *pathError) Error() string {
	return fmt.Sprintf("malformed %s path %q: %v", e.kind, e.path, e.err)
}

func (e *pathError) Unwrap() error {
	return e.err
}

type pathKind int

const (
	modulePath pathKind = iota
	filePath
)

// EscapePath validates a module path and writes each upper-case letter as '!' and its lower case, as the module cache does.
func EscapePath(path string) (string, error) {
	if err := checkModulePath(path); err != nil {
		return "", err
	}
	return escape(path)
}

// EscapeVersion validates a version as a file name element and escapes its upper-case letters as EscapePath does.
func EscapeVersion(v string) (string, error) {
	if checkElem(v, filePath) != nil || strings.Contains(v, "!") {
		return "", &versionError{version: v, err: errors.New("disallowed version string")}
	}
	return escape(v)
}

// CheckFilePath reports whether path may name a file inside a module zip.
func CheckFilePath(path string) error {
	if err := checkPath(path, filePath); err != nil {
		return &pathError{kind: "file", path: path, err: err}
	}
	return nil
}

func escape(s string) (string, error) {
	upper := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '!' || c >= utf8.RuneSelf {
			return "", errors.New("internal error: inconsistency in EscapePath")
		}
		if 'A' <= c && c <= 'Z' {
			upper++
		}
	}
	if upper == 0 {
		return s, nil
	}
	buf := make([]byte, 0, len(s)+upper)
	for i := 0; i < len(s); i++ {
		if c := s[i]; 'A' <= c && c <= 'Z' {
			buf = append(buf, '!', c+'a'-'A')
		} else {
			buf = append(buf, c)
		}
	}
	return string(buf), nil
}

func checkModulePath(path string) error {
	if err := modulePathProblem(path); err != nil {
		return &pathError{kind: "module", path: path, err: err}
	}
	return nil
}

func modulePathProblem(path string) error {
	if err := checkPath(path, modulePath); err != nil {
		return err
	}
	i := strings.IndexByte(path, '/')
	if i < 0 {
		i = len(path)
	}
	if i == 0 {
		return errors.New("leading slash")
	}
	if !strings.Contains(path[:i], ".") {
		return errors.New("missing dot in first path element")
	}
	if path[0] == '-' {
		return errors.New("leading dash in first path element")
	}
	for _, r := range path[:i] {
		if r != '-' && r != '.' && (r < '0' || r > '9') && (r < 'a' || r > 'z') {
			return fmt.Errorf("invalid char %q in first path element", r)
		}
	}
	if _, _, ok := splitPathVersion(path); !ok {
		return errors.New("invalid version")
	}
	return nil
}

func checkPath(path string, kind pathKind) error {
	if !utf8.ValidString(path) {
		return errors.New("invalid UTF-8")
	}
	if path == "" {
		return errors.New("empty string")
	}
	if path[0] == '-' && kind != filePath {
		return errors.New("leading dash")
	}
	if strings.Contains(path, "//") {
		return errors.New("double slash")
	}
	if path[len(path)-1] == '/' {
		return errors.New("trailing slash")
	}
	for elem := range strings.SplitSeq(path, "/") {
		if err := checkElem(elem, kind); err != nil {
			return err
		}
	}
	return nil
}

func checkElem(elem string, kind pathKind) error {
	if elem == "" {
		return errors.New("empty path element")
	}
	if strings.Count(elem, ".") == len(elem) {
		return fmt.Errorf("invalid path element %q", elem)
	}
	if elem[0] == '.' && kind == modulePath {
		return errors.New("leading dot in path element")
	}
	if elem[len(elem)-1] == '.' {
		return errors.New("trailing dot in path element")
	}
	for _, r := range elem {
		if !elemRuneOK(r, kind) {
			return fmt.Errorf("invalid char %q", r)
		}
	}
	short, _, _ := strings.Cut(elem, ".")
	if reservedOnWindows(short) {
		return fmt.Errorf("%q disallowed as path element component on Windows", short)
	}
	if kind == filePath {
		return nil
	}
	if tilde := strings.LastIndexByte(short, '~'); tilde >= 0 && tilde < len(short)-1 {
		digits := true
		for i := tilde + 1; i < len(short); i++ {
			if !isDigit(short[i]) {
				digits = false
				break
			}
		}
		if digits {
			return errors.New("trailing tilde and digits in path element")
		}
	}
	return nil
}

func elemRuneOK(r rune, kind pathKind) bool {
	if r >= utf8.RuneSelf {
		return kind == filePath && unicode.IsLetter(r)
	}
	if '0' <= r && r <= '9' || 'A' <= r && r <= 'Z' || 'a' <= r && r <= 'z' {
		return true
	}
	if kind == filePath {
		return strings.ContainsRune("!#$%&()+,-.=@[]^_{}~ ", r)
	}
	return r == '-' || r == '.' || r == '_' || r == '~'
}

func reservedOnWindows(short string) bool {
	switch len(short) {
	case 3:
		return strings.EqualFold(short, "CON") || strings.EqualFold(short, "PRN") ||
			strings.EqualFold(short, "AUX") || strings.EqualFold(short, "NUL")
	case 4:
		if short[3] < '1' || short[3] > '9' {
			return false
		}
		return strings.EqualFold(short[:3], "COM") || strings.EqualFold(short[:3], "LPT")
	}
	return false
}

func splitPathVersion(path string) (prefix, pathMajor string, ok bool) {
	if strings.HasPrefix(path, "gopkg.in/") {
		return splitGopkgIn(path)
	}
	i := len(path)
	dot := false
	for i > 0 && (isDigit(path[i-1]) || path[i-1] == '.') {
		if path[i-1] == '.' {
			dot = true
		}
		i--
	}
	if i <= 1 || i == len(path) || path[i-1] != 'v' || path[i-2] != '/' {
		return path, "", true
	}
	prefix, pathMajor = path[:i-2], path[i-2:]
	if dot || len(pathMajor) <= 2 || pathMajor[2] == '0' || pathMajor == "/v1" {
		return path, "", false
	}
	return prefix, pathMajor, true
}

func splitGopkgIn(path string) (prefix, pathMajor string, ok bool) {
	i := len(path)
	if strings.HasSuffix(path, "-unstable") {
		i -= len("-unstable")
	}
	for i > 0 && isDigit(path[i-1]) {
		i--
	}
	if i <= 1 || path[i-1] != 'v' || path[i-2] != '.' {
		return path, "", false
	}
	prefix, pathMajor = path[:i-2], path[i-2:]
	if len(pathMajor) <= 2 || pathMajor[2] == '0' && pathMajor != ".v0" {
		return path, "", false
	}
	return prefix, pathMajor, true
}

func checkPathMajor(v, pathMajor string) error {
	if strings.HasPrefix(pathMajor, ".v") && strings.HasSuffix(pathMajor, "-unstable") {
		pathMajor = strings.TrimSuffix(pathMajor, "-unstable")
	}
	if strings.HasPrefix(v, "v0.0.0-") && pathMajor == ".v1" {
		return nil
	}
	m := major(v)
	want := pathMajor
	switch {
	case pathMajor == "":
		if m == "v0" || m == "v1" || build(v) == "+incompatible" {
			return nil
		}
		want = "v0 or v1"
	case pathMajor[0] == '/' || pathMajor[0] == '.':
		if m == pathMajor[1:] {
			return nil
		}
		want = pathMajor[1:]
	}
	return &versionError{version: v, err: fmt.Errorf("should be %s, not %s", want, m)}
}
