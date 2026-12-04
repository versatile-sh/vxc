package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/versatile-sh/vxc/kit/memory"
)

// SuiteNames are the two spellings of the suite file, vxc.yml, which holds one section per tool.
var SuiteNames = []string{"vxc.yml", "vxc.yaml"}

// Tools are the sections of the suite file, one per tool; load is reserved and takes no key yet.
var Tools = []string{"lint", "fmt", "test", "load"}

const (
	strictKey = "strict"
	memoryKey = "memory"
)

// Section is the configuration of one tool: a whole per-tool file, or the tool's section of a suite file.
type Section struct {
	Path   string
	Tool   string
	Node   *yaml.Node
	Strict bool
	Warn   io.Writer
	Memory memory.Config
}

// String names the source as -explain-config prints it.
func (s Section) String() string {
	if s.Tool == "" {
		return s.Path
	}
	return s.Path + " (" + s.Tool + ": section)"
}

// Check reports the keys of the section that t does not declare: an error when strict, a warning on Warn otherwise.
func (s Section) Check(t reflect.Type) error { return s.report(UnknownKeys(s.Node, t)) }

// CheckKeys is Check for a flat mapping whose keys must be in known.
func (s Section) CheckKeys(known []string) error { return s.report(UnknownIn(s.Node, known)) }

func (s Section) report(found []KeyError) error {
	if len(found) == 0 {
		return nil
	}
	lines := make([]string, len(found))
	for i, e := range found {
		lines[i] = s.Path + ":" + strconv.Itoa(e.Line) + ": " + s.prefix() + e.Error()
	}
	if s.Strict {
		return errors.New(strings.Join(lines, "\n"))
	}
	if s.Warn != nil {
		for _, l := range lines {
			fmt.Fprintln(s.Warn, "warning: "+l+" (ignored: strict is false)")
		}
	}
	return nil
}

func (s Section) prefix() string {
	if s.Tool == "" {
		return ""
	}
	return s.Tool + ": "
}

// Decode fills v from the section; an empty section leaves v as it is.
func (s Section) Decode(v any) error {
	if s.Node == nil || s.Node.Kind == 0 {
		return nil
	}
	return s.Node.Decode(v)
}

// ReadSection reads a whole per-tool file as a strict section; an empty file is an empty section.
func ReadSection(path string) (Section, error) {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return Section{}, err
	}
	n, err := parseNode(path, data)
	return Section{Path: path, Node: n, Strict: true}, err
}

func parseNode(path string, data []byte) (*yaml.Node, error) {
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		lines := []string{}
		for _, f := range fromYAML(err) {
			lines = append(lines, path+":"+strconv.Itoa(f.line)+": "+f.msg)
		}
		return nil, errors.New(strings.Join(lines, "\n"))
	}
	if root.Kind == yaml.DocumentNode && len(root.Content) > 0 {
		return root.Content[0], nil
	}
	return &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Line: 1}, nil
}

// Suite is a parsed suite file: its path, its strict setting and each tool's section.
type Suite struct {
	Path     string
	Strict   bool
	Memory   memory.Config
	sections map[string]*yaml.Node
}

type suiteFile struct {
	Strict *bool         `yaml:"strict"`
	Memory memory.Config `yaml:"memory"`
	Lint   yaml.Node     `yaml:"lint"`
	Fmt    yaml.Node     `yaml:"fmt"`
	Test   yaml.Node     `yaml:"test"`
	Load   yaml.Node     `yaml:"load"`
}

// LoadSuite reads the suite file at path: unknown top-level keys, a misspelled section among them, are errors unless strict
// is false, which turns them and every unknown key of a section into warnings on warn.
func LoadSuite(path string, warn io.Writer) (*Suite, error) {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, err
	}
	n, err := parseNode(path, data)
	if err != nil {
		return nil, err
	}
	var f suiteFile
	if err := n.Decode(&f); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if err := f.Memory.Validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	s := &Suite{Path: path, Strict: f.Strict == nil || *f.Strict, Memory: f.Memory, sections: map[string]*yaml.Node{}}
	for _, k := range mappingKeys(n) {
		if slices.Contains(Tools, k.Value) {
			s.sections[k.Value] = value(n, k.Value)
		}
	}
	top := Section{Path: path, Node: n, Strict: s.Strict, Warn: warn}
	if err := top.CheckKeys(append(slices.Clone(Tools), strictKey, memoryKey)); err != nil {
		return nil, err
	}
	if mem := value(n, memoryKey); mem != nil {
		if err := (Section{Path: path, Node: mem, Strict: s.Strict, Warn: warn}).Check(reflect.TypeFor[memory.Config]()); err != nil {
			return nil, err
		}
	}
	if load, ok := s.Section("load", warn); ok {
		if err := load.CheckKeys(nil); err != nil {
			return nil, err
		}
	}
	return s, nil
}

// Section returns the section of tool and whether the file has one.
func (s *Suite) Section(tool string, warn io.Writer) (Section, bool) {
	if s == nil {
		return Section{}, false
	}
	n, ok := s.sections[tool]
	if ok && n.Tag == "!!null" {
		n = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Line: n.Line}
	}
	return Section{Path: s.Path, Tool: tool, Node: n, Strict: s.Strict, Warn: warn, Memory: s.Memory}, ok
}

// Nearest returns the nearest file named one of names from start up to stop ("" is the folder holding .git), legacy names only
// where none of names is; two of names in one folder is an error.
func Nearest(start, stop string, names []string, legacy ...string) (string, error) {
	dirs, err := folders(start, stop)
	for _, dir := range dirs {
		found, err := inFolder(dir, names)
		if err == nil && found == "" {
			found, err = inFolder(dir, legacy)
		}
		if err != nil || found != "" {
			return found, err
		}
	}
	return "", err
}

func folders(start, stop string) ([]string, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return nil, err
	}
	if stop != "" {
		stop, _ = filepath.Abs(stop)
	}
	var out []string
	for {
		out = append(out, dir)
		if dir == stop || filepath.Dir(dir) == dir || stop == "" && exists(filepath.Join(dir, ".git")) {
			return out, nil
		}
		dir = filepath.Dir(dir)
	}
}

func inFolder(dir string, names []string) (string, error) {
	var found []string
	for _, name := range names {
		if p := filepath.Join(dir, name); exists(p) {
			found = append(found, p)
		}
	}
	switch len(found) {
	case 0:
		return "", nil
	case 1:
		return found[0], nil
	}
	return "", fmt.Errorf("both %s and %s exist; keep one", found[0], found[1])
}

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// Source is the configuration a tool runs with and what it shadows.
type Source struct {
	Section  Section
	Found    bool
	Shadowed string
}

// Resolve picks the configuration of tool: the tool's section of the nearest suite file that has one, from start up to stop (as
// Nearest), wins over the per-tool file own finds, which it then shadows whole; Found is false when there is neither.
func Resolve(start, stop, tool string, own func() (string, error), warn io.Writer) (Source, error) {
	toolPath, err := own()
	if err != nil {
		return Source{}, err
	}
	sec, ok, err := suiteSection(start, stop, tool, warn)
	switch {
	case err != nil:
		return Source{}, err
	case ok:
		if toolPath != "" && warn != nil {
			fmt.Fprintf(warn, "warning: %s is ignored: %s has a %s: section, which wins whole (add extends or move its keys there)\n", toolPath, sec.Path, tool)
		}
		return Source{Section: sec, Found: true, Shadowed: toolPath}, nil
	case toolPath == "":
		return Source{}, nil
	}
	sec, err = ReadSection(toolPath)
	sec.Warn = warn
	return Source{Section: sec, Found: true}, err
}

func suiteSection(start, stop, tool string, warn io.Writer) (Section, bool, error) {
	dirs, err := folders(start, stop)
	for _, dir := range dirs {
		path, err := inFolder(dir, SuiteNames)
		if err != nil {
			return Section{}, false, err
		}
		if path == "" {
			continue
		}
		suite, err := LoadSuite(path, warn)
		if err != nil {
			return Section{}, false, err
		}
		if sec, ok := suite.Section(tool, warn); ok {
			return sec, true, nil
		}
	}
	return Section{}, false, err
}

// SuitePath returns the suite file of dir: the spelling that exists, else vxc.yml.
func SuitePath(dir string) (string, error) {
	found, err := inFolder(dir, SuiteNames)
	if err != nil || found != "" {
		return found, err
	}
	return filepath.Join(dir, SuiteNames[0]), nil
}

// Open reads the file a -config flag names: the section of tool when it is a suite file, the whole file otherwise.
func Open(path, tool string, warn io.Writer) (Section, error) {
	if !IsSuite(path) {
		sec, err := ReadSection(path)
		sec.Warn = warn
		return sec, err
	}
	suite, err := LoadSuite(path, warn)
	if err != nil {
		return Section{}, err
	}
	sec, ok := suite.Section(tool, warn)
	if !ok {
		return Section{}, fmt.Errorf("%s has no %s: section", path, tool)
	}
	return sec, nil
}

// IsSuite reports whether path names a suite file.
func IsSuite(path string) bool { return slices.Contains(SuiteNames, filepath.Base(path)) }

// SetSection writes body, the text of a per-tool file, as the tool section of the suite file at path, creating the file when it
// is missing; replacing a section the file already has needs force.
func SetSection(path, tool, body string, force bool) error {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	out, err := WithSection(path, data, tool, body, force)
	if err != nil {
		return err
	}
	return WriteFile(path, out)
}

// WriteFile replaces the file at path with data, creating it with mode 0644 when it is missing, as a file meant to be committed.
func WriteFile(path string, data []byte) error {
	f, err := os.OpenFile(filepath.Clean(path), os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	_, werr := f.Write(data)
	return errors.Join(werr, f.Close())
}

// WithSection returns data, the text of the suite file at path, with body as its tool section, keeping the rest as written.
func WithSection(path string, data []byte, tool, body string, force bool) ([]byte, error) {
	if len(data) == 0 {
		data = []byte("# yaml-language-server: $schema=" + SchemaURL + "\n")
	}
	lines := strings.SplitAfter(string(data), "\n")
	n, err := parseNode(path, data)
	if err != nil {
		return nil, err
	}
	keys := mappingKeys(n)
	if i := slices.IndexFunc(keys, func(k *yaml.Node) bool { return k.Value == tool }); i >= 0 {
		if !force {
			return nil, fmt.Errorf("%s already has a %s: section; use -force to replace it", path, tool)
		}
		end := len(lines)
		if i+1 < len(keys) {
			end = keys[i+1].Line - 1
		}
		lines = slices.Delete(lines, keys[i].Line-1, end)
	}
	var b bytes.Buffer
	b.WriteString(strings.Join(lines, ""))
	if b.Len() > 0 && !bytes.HasSuffix(b.Bytes(), []byte("\n")) {
		b.WriteByte('\n')
	}
	b.WriteString(tool + ":\n")
	for l := range strings.Lines(body) {
		if strings.TrimSpace(l) == "" {
			b.WriteString("\n")
			continue
		}
		b.WriteString("  " + strings.TrimRight(l, "\n") + "\n")
	}
	return b.Bytes(), nil
}

// SchemaURL is the JSON schema of the suite file, for the yaml-language-server hint.
const SchemaURL = "https://raw.githubusercontent.com/versatile-sh/vxc/main/docs/vxc.schema.json"
