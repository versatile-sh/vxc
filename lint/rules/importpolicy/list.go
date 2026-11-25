package importpolicy

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

const gostd = "$gostd"

type entry struct {
	text string
	desc string
}

type list struct {
	literals  map[string]string
	std       bool
	stdDesc   string
	total     int
	stdLookup func() []entry
	once      sync.Once
	sorted    []entry
}

func newList(texts, descs []string, stdLookup func() []entry) *list {
	l := &list{total: len(texts), stdLookup: stdLookup, literals: map[string]string{}}
	for i, t := range texts {
		if t == gostd {
			l.std, l.stdDesc = true, descs[i]
			continue
		}
		l.literals[t] = descs[i]
	}
	return l
}

func (l *list) build() {
	merged := make(map[string]string, len(l.literals))
	for t, d := range l.literals {
		merged[t] = d
	}
	if l.std {
		for _, e := range l.stdLookup() {
			merged[e.text] = l.stdDesc
		}
	}
	l.sorted = make([]entry, 0, len(merged))
	for t, d := range merged {
		l.sorted = append(l.sorted, entry{t, d})
	}
	slices.SortFunc(l.sorted, func(a, b entry) int { return strings.Compare(a.text, b.text) })
}

func floor(sorted []entry, p string) (int, bool) {
	i, found := slices.BinarySearchFunc(sorted, p, func(e entry, t string) int { return strings.Compare(e.text, t) })
	if found {
		return i, true
	}
	return i - 1, i > 0
}

func (l *list) match(p string) (n int, desc string, ok bool) {
	l.once.Do(l.build)
	if i, found := slices.BinarySearchFunc(l.sorted, p+"$", func(e entry, t string) int { return strings.Compare(e.text, t) }); found {
		n, desc, ok = len(p)+1, l.sorted[i].desc, true
	}
	if i, has := floor(l.sorted, p); has {
		c := l.sorted[i]
		if !strings.HasSuffix(c.text, "$") && strings.HasPrefix(p, c.text) && len(c.text) > n &&
			(strings.ContainsAny(c.text, "/.") || !strings.Contains(p, ".")) {
			n, desc, ok = len(c.text), c.desc, true
		}
	}
	return n, desc, ok
}

func stdDirs(goroot string) func() []entry {
	var once sync.Once
	var dirs []entry
	return func() []entry {
		once.Do(func() { dirs = readStdDirs(goroot) })
		return dirs
	}
}

func readStdDirs(goroot string) []entry {
	root := goroot
	if root == "" {
		root = gorootDir()
	}
	if root == "" {
		return nil
	}
	ents, err := os.ReadDir(filepath.Join(root, "src"))
	if err != nil {
		return nil
	}
	var dirs []entry
	for _, e := range ents {
		if e.IsDir() {
			dirs = append(dirs, entry{text: e.Name()})
		}
	}
	slices.SortFunc(dirs, func(a, b entry) int { return strings.Compare(a.text, b.text) })
	return dirs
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
