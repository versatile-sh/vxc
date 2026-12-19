package importpolicy

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
)

const gostd = "$gostd"

var notStdPackages = map[string]bool{"builtin": true}

type list struct {
	prefixes map[string]string
	exacts   map[string]string
	std      bool
	stdDesc  string
	total    int
	stdSet   func() map[string]struct{}
}

func newList(texts, descs []string, stdSet func() map[string]struct{}) *list {
	l := &list{total: len(texts), prefixes: map[string]string{}, exacts: map[string]string{}, stdSet: stdSet}
	for i, t := range texts {
		switch {
		case t == gostd:
			l.std, l.stdDesc = true, descs[i]
		case strings.HasSuffix(t, "$"):
			l.exacts[strings.TrimSuffix(t, "$")] = descs[i]
		default:
			l.prefixes[t] = descs[i]
		}
	}
	return l
}

func (l *list) match(p string) (n int, desc string, ok bool) {
	var std bool
	take := func(length int, d string, fromStd bool) {
		if !ok || length > n || length == n && fromStd && !std {
			n, desc, ok, std = length, d, true, fromStd
		}
	}
	for t, d := range l.prefixes {
		if strings.HasPrefix(p, t) {
			take(len(t), d, false)
		}
	}
	if d, found := l.exacts[p]; found {
		take(len(p)+1, d, false)
	}
	if l.std {
		if _, found := l.stdSet()[p]; found {
			take(len(p)+1, l.stdDesc, true)
		}
	}
	return n, desc, ok
}

func stdPackages(goroot string) func() map[string]struct{} {
	var once sync.Once
	var set map[string]struct{}
	return func() map[string]struct{} {
		once.Do(func() { set = readStdPackages(goroot) })
		return set
	}
}

func readStdPackages(goroot string) map[string]struct{} {
	set := map[string]struct{}{}
	root := goroot
	if root == "" {
		root = gorootDir()
	}
	if root == "" {
		return set
	}
	walkPackages(filepath.Join(root, "src"), "", set)
	return set
}

func walkPackages(dir, rel string, set map[string]struct{}) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	hasGo := false
	for _, e := range ents {
		name := e.Name()
		if isDir(dir, e) {
			if name != "testdata" && !strings.HasPrefix(name, ".") && !strings.HasPrefix(name, "_") {
				walkPackages(filepath.Join(dir, name), joinImport(rel, name), set)
			}
			continue
		}
		if strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") {
			hasGo = true
		}
	}
	if hasGo && rel != "" && !notStdPackages[rel] {
		set[rel] = struct{}{}
	}
}

func isDir(dir string, e fs.DirEntry) bool {
	if e.IsDir() {
		return true
	}
	if e.Type()&fs.ModeSymlink == 0 {
		return false
	}
	fi, err := os.Stat(filepath.Join(dir, e.Name()))
	return err == nil && fi.IsDir()
}

func joinImport(rel, name string) string {
	if rel == "" {
		return name
	}
	return rel + "/" + name
}

func gorootDir() string {
	bin, err := exec.LookPath("go")
	if err != nil {
		return ""
	}
	if bin, err = filepath.EvalSymlinks(bin); err != nil {
		return ""
	}
	return filepath.Dir(filepath.Dir(bin))
}
