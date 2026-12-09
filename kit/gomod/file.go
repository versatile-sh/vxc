// Package gomod reads go.mod and go.work files, escapes module cache paths and orders semantic versions, with the
// rules of the go command and no package-level state, so linking it costs a binary no start-up work.
package gomod

import (
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
)

// File is a parsed go.mod; Go and Toolchain are empty when the file has no such directive.
type File struct {
	Module    *Module
	Go        string
	Toolchain string
	Godebug   []Godebug
	Require   []Require
	Exclude   []Version
	Replace   []Replace
	Retract   []Retract
	Tool      []string
	Ignore    []string
}

// Module is the module directive with the deprecation notice of its comments.
type Module struct {
	Path       string
	Deprecated string
}

// Godebug is one godebug key=value setting.
type Godebug struct {
	Key   string
	Value string
}

// Require is one required module version, marked indirect by its "// indirect" comment.
type Require struct {
	Mod      Version
	Indirect bool
}

// Replace maps Old, any version when Old.Version is empty, to New, a directory when New.Version is empty.
type Replace struct {
	Old Version
	New Version
}

// Retract is a closed interval of retracted versions and the comment that explains it.
type Retract struct {
	Low       string
	High      string
	Rationale string
}

// Work is a parsed go.work; Use holds the module directories as written.
type Work struct {
	Go        string
	Toolchain string
	Godebug   []Godebug
	Use       []string
	Replace   []Replace
}

// Parse reads a main module's go.mod, rejecting unknown directives and versions that are not semantic versions.
func Parse(file string, data []byte) (*File, error) {
	return parseMod(file, data, true)
}

// ParseLax reads a dependency's go.mod: it keeps module, go, require, retract and ignore and skips everything else.
func ParseLax(file string, data []byte) (*File, error) {
	return parseMod(file, data, false)
}

// ParseWork reads a go.work file.
func ParseWork(file string, data []byte) (*Work, error) {
	stmts, err := parse(file, data)
	if err != nil {
		return nil, err
	}
	w := &Work{}
	r := &reporter{file: file}
	for _, s := range stmts {
		if !s.block {
			w.add(r, s, s.tokens[0], s.tokens[1:])
			continue
		}
		if len(s.tokens) > 1 || !workBlock(s.tokens[0]) {
			r.errorf(s, "unknown block type: %s", strings.Join(s.tokens, " "))
			continue
		}
		for _, l := range s.lines {
			w.add(r, l, s.tokens[0], l.tokens)
		}
	}
	if err := r.result(); err != nil {
		return nil, err
	}
	return w, nil
}

func parseMod(file string, data []byte, strict bool) (*File, error) {
	stmts, err := parse(file, data)
	if err != nil {
		return nil, err
	}
	f := &File{}
	r := &reporter{file: file}
	for _, s := range stmts {
		if !s.block {
			f.add(r, nil, s, s.tokens[0], s.tokens[1:], strict)
			continue
		}
		if len(s.tokens) > 1 || !modBlock(s.tokens[0]) {
			if strict {
				r.errorf(s, "unknown block type: %s", strings.Join(s.tokens, " "))
			}
			continue
		}
		for _, l := range s.lines {
			f.add(r, s, l, s.tokens[0], l.tokens, strict)
		}
	}
	if err := r.result(); err != nil {
		return nil, err
	}
	return f, nil
}

func modBlock(verb string) bool {
	switch verb {
	case "module", "godebug", "require", "exclude", "replace", "retract", "tool", "ignore":
		return true
	}
	return false
}

func workBlock(verb string) bool {
	switch verb {
	case "godebug", "use", "replace":
		return true
	}
	return false
}

type reporter struct {
	file string
	errs ErrorList
}

func (r *reporter) add(n *node, verb, modPath string, err error) {
	r.errs = append(r.errs, &Error{File: r.file, Line: n.pos.line, Col: n.pos.col, Verb: verb, ModPath: modPath, Err: err})
}

func (r *reporter) errorf(n *node, format string, args ...any) {
	r.add(n, "", "", fmt.Errorf(format, args...))
}

func (r *reporter) result() error {
	if len(r.errs) == 0 {
		return nil
	}
	return r.errs
}

func (f *File) add(r *reporter, block, n *node, verb string, args []string, strict bool) {
	if !strict {
		switch verb {
		case "go", "module", "retract", "require", "ignore":
		default:
			return
		}
	}
	switch verb {
	default:
		r.errorf(n, "unknown directive: %s", verb)
	case "go":
		f.Go = addGo(r, n, f.Go, args, strict)
	case "toolchain":
		f.Toolchain = addToolchain(r, n, f.Toolchain, args)
	case "module":
		f.addModule(r, block, n, args)
	case "godebug":
		if g, ok := godebug(r, n, args); ok {
			f.Godebug = append(f.Godebug, g)
		}
	case "require", "exclude":
		v, ok := requirement(r, n, verb, args)
		if !ok {
			return
		}
		if verb == "require" {
			f.Require = append(f.Require, Require{Mod: v, Indirect: indirect(n)})
		} else {
			f.Exclude = append(f.Exclude, v)
		}
	case "replace":
		if rep, ok := replacement(r, n, verb, args); ok {
			f.Replace = append(f.Replace, rep)
		}
	case "retract":
		f.addRetract(r, block, n, args, strict)
	case "tool", "ignore":
		if len(args) != 1 {
			r.errorf(n, "%s directive expects exactly one argument", verb)
			return
		}
		s, err := unquote(args[0])
		if err != nil {
			r.errorf(n, "invalid quoted string: %v", err)
			return
		}
		if verb == "tool" {
			f.Tool = append(f.Tool, s)
		} else {
			f.Ignore = append(f.Ignore, s)
		}
	}
}

func (w *Work) add(r *reporter, n *node, verb string, args []string) {
	switch verb {
	default:
		r.errorf(n, "unknown directive: %s", verb)
	case "go":
		w.Go = addGo(r, n, w.Go, args, true)
	case "toolchain":
		w.Toolchain = addToolchain(r, n, w.Toolchain, args)
	case "godebug":
		if g, ok := godebug(r, n, args); ok {
			w.Godebug = append(w.Godebug, g)
		}
	case "use":
		if len(args) != 1 {
			r.errorf(n, "usage: %s local/dir", verb)
			return
		}
		s, err := unquote(args[0])
		if err != nil {
			r.errorf(n, "invalid quoted string: %v", err)
			return
		}
		w.Use = append(w.Use, s)
	case "replace":
		if rep, ok := replacement(r, n, verb, args); ok {
			w.Replace = append(w.Replace, rep)
		}
	}
}

func addGo(r *reporter, n *node, cur string, args []string, strict bool) string {
	if cur != "" {
		r.errorf(n, "repeated go statement")
		return cur
	}
	if len(args) != 1 {
		r.errorf(n, "go directive expects exactly one argument")
		return cur
	}
	if goVersionOK(args[0]) {
		return args[0]
	}
	if !strict {
		if v, ok := laxGoVersion(args[0]); ok {
			return v
		}
	}
	r.errorf(n, "invalid go version '%s': must match format 1.23.0", args[0])
	return cur
}

func addToolchain(r *reporter, n *node, cur string, args []string) string {
	if cur != "" {
		r.errorf(n, "repeated toolchain statement")
		return cur
	}
	if len(args) != 1 {
		r.errorf(n, "toolchain directive expects exactly one argument")
		return cur
	}
	if name := args[0]; name == "default" || name == "go1" || strings.HasPrefix(name, "go1.") {
		return name
	}
	r.errorf(n, "invalid toolchain version '%s': must match format go1.23.0 or default", args[0])
	return cur
}

func (f *File) addModule(r *reporter, block, n *node, args []string) {
	if f.Module != nil {
		r.errorf(n, "repeated module statement")
		return
	}
	f.Module = &Module{Deprecated: deprecation(directiveComment(block, n))}
	if len(args) != 1 {
		r.errorf(n, "usage: module module/path")
		return
	}
	s, err := unquote(args[0])
	if err != nil {
		r.errorf(n, "invalid quoted string: %v", err)
		return
	}
	f.Module.Path = s
}

func godebug(r *reporter, n *node, args []string) (Godebug, bool) {
	if len(args) != 1 || strings.ContainsAny(args[0], "\"`',") {
		r.errorf(n, "usage: godebug key=value")
		return Godebug{}, false
	}
	key, value, ok := strings.Cut(args[0], "=")
	if !ok {
		r.errorf(n, "usage: godebug key=value")
		return Godebug{}, false
	}
	return Godebug{Key: key, Value: value}, true
}

func requirement(r *reporter, n *node, verb string, args []string) (Version, bool) {
	if len(args) != 2 {
		r.errorf(n, "usage: %s module/path v1.2.3", verb)
		return Version{}, false
	}
	s, err := unquote(args[0])
	if err != nil {
		r.errorf(n, "invalid quoted string: %v", err)
		return Version{}, false
	}
	v, err := canonicalArg(verb, s, args[1])
	if err != nil {
		r.add(n, "", "", err)
		return Version{}, false
	}
	_, pathMajor, ok := splitPathVersion(s)
	if !ok {
		r.errorf(n, "invalid module path")
		return Version{}, false
	}
	if err := checkPathMajor(v, pathMajor); err != nil {
		r.add(n, verb, s, err)
		return Version{}, false
	}
	return Version{Path: s, Version: v}, true
}

func replacement(r *reporter, n *node, verb string, args []string) (Replace, bool) {
	arrow := 2
	if len(args) >= 2 && args[1] == "=>" {
		arrow = 1
	}
	if len(args) < arrow+2 || len(args) > arrow+3 || args[arrow] != "=>" {
		r.errorf(n, "usage: %s module/path [v1.2.3] => other/module v1.4\n\t or %s module/path [v1.2.3] => ../local/directory", verb, verb)
		return Replace{}, false
	}
	s, err := unquote(args[0])
	if err != nil {
		r.errorf(n, "invalid quoted string: %v", err)
		return Replace{}, false
	}
	_, pathMajor, ok := splitPathVersion(s)
	if !ok {
		r.add(n, verb, s, errors.New("invalid module path"))
		return Replace{}, false
	}
	var v string
	if arrow == 2 {
		if v, err = canonicalArg(verb, s, args[1]); err != nil {
			r.add(n, "", "", err)
			return Replace{}, false
		}
		if err := checkPathMajor(v, pathMajor); err != nil {
			r.add(n, verb, s, err)
			return Replace{}, false
		}
	}
	ns, err := unquote(args[arrow+1])
	if err != nil {
		r.errorf(n, "invalid quoted string: %v", err)
		return Replace{}, false
	}
	nv := ""
	if len(args) == arrow+2 {
		if !isDirectoryPath(ns) {
			if strings.Contains(ns, "@") {
				r.errorf(n, "replacement module must match format 'path version', not 'path@version'")
				return Replace{}, false
			}
			r.errorf(n, "replacement module without version must be directory path (rooted or starting with . or ..)")
			return Replace{}, false
		}
		if filepath.Separator == '/' && strings.Contains(ns, `\`) {
			r.errorf(n, "replacement directory appears to be Windows path (on a non-windows system)")
			return Replace{}, false
		}
	}
	if len(args) == arrow+3 {
		if nv, err = canonicalArg(verb, ns, args[arrow+2]); err != nil {
			r.add(n, "", "", err)
			return Replace{}, false
		}
		if isDirectoryPath(ns) {
			r.errorf(n, "replacement module directory path %q cannot have version", ns)
			return Replace{}, false
		}
	}
	return Replace{Old: Version{Path: s, Version: v}, New: Version{Path: ns, Version: nv}}, true
}

func (f *File) addRetract(r *reporter, block, n *node, args []string, strict bool) {
	rationale := directiveComment(block, n)
	low, high, rest, err := retractInterval(args)
	if err != nil {
		if strict {
			r.add(n, "", "", err)
		}
		return
	}
	if len(rest) > 0 && strict {
		r.errorf(n, "unexpected token after version: %q", rest[0])
		return
	}
	f.Retract = append(f.Retract, Retract{Low: low, High: high, Rationale: rationale})
}

func retractInterval(toks []string) (low, high string, rest []string, err error) {
	if len(toks) == 0 || toks[0] == "(" {
		return "", "", nil, errors.New("expected '[' or version")
	}
	if toks[0] != "[" {
		v, err := retractVersion(toks[0])
		return v, v, toks[1:], err
	}
	toks = toks[1:]
	if len(toks) == 0 {
		return "", "", nil, errors.New("expected version after '['")
	}
	if low, err = retractVersion(toks[0]); err != nil {
		return "", "", nil, err
	}
	toks = toks[1:]
	if len(toks) == 0 || toks[0] != "," {
		return "", "", nil, errors.New("expected ',' after version")
	}
	toks = toks[1:]
	if len(toks) == 0 {
		return "", "", nil, errors.New("expected version after ','")
	}
	if high, err = retractVersion(toks[0]); err != nil {
		return "", "", nil, err
	}
	toks = toks[1:]
	if len(toks) == 0 || toks[0] != "]" {
		return "", "", nil, errors.New("expected ']' after version")
	}
	return low, high, toks[1:], nil
}

func retractVersion(tok string) (string, error) {
	t, err := unquote(tok)
	if err != nil {
		return "", &Error{Verb: "retract", Err: &versionError{version: tok, err: err}}
	}
	return t, nil
}

func canonicalArg(verb, path, tok string) (string, error) {
	t, err := unquote(tok)
	if err != nil {
		return "", &Error{Verb: verb, ModPath: path, Err: &versionError{version: tok, err: err}}
	}
	cv := canonicalVersion(t)
	if cv == "" {
		return "", &Error{Verb: verb, ModPath: path, Err: &versionError{version: t, err: errors.New("must be of the form v1.2.3")}}
	}
	return cv, nil
}

func unquote(t string) (string, error) {
	if strings.HasPrefix(t, `"`) {
		return strconv.Unquote(t)
	}
	if strings.ContainsAny(t, "\"'`") {
		return "", errors.New("unquoted string cannot contain quote")
	}
	return t, nil
}

func indirect(n *node) bool {
	f := strings.Fields(strings.TrimPrefix(n.trailing, "//"))
	return len(f) == 1 && f[0] == "indirect" || len(f) > 1 && f[0] == "indirect;"
}

func isDirectoryPath(ns string) bool {
	return ns == "." || strings.HasPrefix(ns, "./") || strings.HasPrefix(ns, `.\`) ||
		ns == ".." || strings.HasPrefix(ns, "../") || strings.HasPrefix(ns, `..\`) ||
		strings.HasPrefix(ns, "/") || strings.HasPrefix(ns, `\`) ||
		len(ns) >= 2 && ('A' <= ns[0] && ns[0] <= 'Z' || 'a' <= ns[0] && ns[0] <= 'z') && ns[1] == ':'
}

func directiveComment(block, n *node) string {
	src := n
	if block != nil && !n.annotated() {
		src = block
	}
	lines := make([]string, 0, len(src.before)+1)
	for _, c := range src.before {
		lines = append(lines, strings.TrimSpace(strings.TrimPrefix(c, "//")))
	}
	if src.trailing != "" {
		lines = append(lines, strings.TrimSpace(strings.TrimPrefix(src.trailing, "//")))
	}
	return strings.Join(lines, "\n")
}

func deprecation(text string) string {
	const marker = "Deprecated:"
	for i := 0; i < len(text); i++ {
		var rest string
		switch {
		case i == 0 && strings.HasPrefix(text, marker):
			rest = text[len(marker):]
		case strings.HasPrefix(text[i:], "\n\n"+marker):
			rest = text[i+2+len(marker):]
		default:
			continue
		}
		rest = strings.TrimLeft(rest, " ")
		if j := strings.Index(rest, "\n\n"); j >= 0 {
			return rest[:j]
		}
		return rest
	}
	return ""
}

func goVersionOK(s string) bool {
	i, ok := goNumber(s, 0, false)
	if !ok || i == len(s) || s[i] != '.' {
		return false
	}
	if i, ok = goNumber(s, i+1, true); !ok {
		return false
	}
	if i < len(s) && s[i] == '.' {
		if i, ok = goNumber(s, i+1, true); !ok {
			return false
		}
	}
	if i == len(s) {
		return true
	}
	j := i
	for j < len(s) && 'a' <= s[j] && s[j] <= 'z' {
		j++
	}
	k := j
	for k < len(s) && isDigit(s[k]) {
		k++
	}
	return j > i && k > j && k == len(s)
}

func laxGoVersion(v string) (string, bool) {
	s := strings.TrimPrefix(v, "v")
	i, ok := goNumber(s, 0, false)
	if !ok || i == len(s) || s[i] != '.' {
		return "", false
	}
	j, ok := goNumber(s, i+1, true)
	if !ok || j == len(s) || strings.IndexByte(s[j+1:], '\n') >= 0 {
		return "", false
	}
	return s[:j], true
}

func goNumber(s string, i int, zero bool) (int, bool) {
	j := i
	for j < len(s) && isDigit(s[j]) {
		j++
	}
	if j == i {
		return j, false
	}
	if s[i] == '0' {
		return j, zero && j == i+1
	}
	return j, true
}

func isDigit(c byte) bool {
	return '0' <= c && c <= '9'
}
