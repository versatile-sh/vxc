package load

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type dirInfo struct {
	name                               string
	goFiles, testFiles, xtestFiles     []string
	imports, testImports, xtestImports []string
	embeds, testEmbeds, xtestEmbeds    []string
}

func (m *matcher) scanDir(dir string, ents []os.DirEntry) (*dirInfo, bool) {
	s := m.get()
	defer m.put(s)
	d := &dirInfo{}
	imps, embs := &s.imps, &s.embs
	for c := range imps {
		imps[c], embs[c] = imps[c][:0], embs[c][:0]
	}
	upper := false
	for _, e := range ents {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if name[0] == '_' || name[0] == '.' {
			continue
		}
		ext := fileExt(name)
		if ext != ".go" {
			if foreignExt(ext) || asmExt(ext) {
				return nil, false
			}
			continue
		}
		path := dir + string(filepath.Separator) + name
		switch t := e.Type(); {
		case t == fs.ModeSymlink:
			if fi, err := os.Stat(path); err == nil && fi.IsDir() {
				continue
			}
		case t != 0:
			return nil, false
		}
		upper = upper || hasFoldable(name)
		if !m.goodName(name) {
			continue
		}
		match, ok := m.file(s, path)
		if !ok {
			return nil, false
		}
		if !match {
			continue
		}
		if s.cgo {
			return nil, false
		}
		pkg := s.src[s.pkg.start:s.pkg.end]
		if string(pkg) == "documentation" {
			continue
		}
		isTest := strings.HasSuffix(name, "_test.go")
		class := 0
		if isTest {
			class = 1
			if bytesHasSuffix(pkg, "_test") && string(pkg) != d.name {
				class = 2
				pkg = pkg[:len(pkg)-len("_test")]
			}
		}
		switch {
		case d.name == "":
			d.name = s.str(pkg)
		case string(pkg) != d.name:
			return nil, false
		}
		switch class {
		case 0:
			d.goFiles = append(d.goFiles, name)
		case 1:
			d.testFiles = append(d.testFiles, name)
		default:
			d.xtestFiles = append(d.xtestFiles, name)
		}
		for _, sp := range s.spans {
			imps[class] = append(imps[class], s.str(s.src[sp.start:sp.end]))
		}
		embs[class] = append(embs[class], s.embeds...)
	}
	if d.name == "" || upper && collides(ents) {
		return nil, false
	}
	d.imports, d.testImports, d.xtestImports = sortedUnique(imps[0]), sortedUnique(imps[1]), sortedUnique(imps[2])
	d.embeds, d.testEmbeds, d.xtestEmbeds = sortedUnique(embs[0]), sortedUnique(embs[1]), sortedUnique(embs[2])
	return d, true
}

func bytesHasSuffix(b []byte, suffix string) bool {
	return len(b) >= len(suffix) && string(b[len(b)-len(suffix):]) == suffix
}

func hasFoldable(name string) bool {
	for i := 0; i < len(name); i++ {
		if c := name[i]; c >= 'A' && c <= 'Z' || c >= 0x80 {
			return true
		}
	}
	return false
}

func collides(ents []os.DirEntry) bool {
	seen := map[string]string{}
	for _, e := range ents {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") {
			continue
		}
		fold := strings.ToLower(name)
		if other, ok := seen[fold]; ok && other != name {
			return true
		}
		seen[fold] = name
	}
	return false
}

func sortedUnique(list []string) []string {
	if len(list) == 0 {
		return nil
	}
	out := slices.Clone(list)
	slices.Sort(out)
	return slices.Compact(out)
}
