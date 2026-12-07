package typed

import (
	"maps"
	"slices"
)

func encodePackages(pkgs []*Package) ([]byte, error) {
	index := map[string]int{}
	var table []string
	var body encoder
	str := func(s string) {
		i, ok := index[s]
		if !ok {
			i = len(table)
			index[s] = i
			table = append(table, s)
		}
		body.num(i)
	}
	strs := func(xs []string) {
		body.num(len(xs))
		for _, x := range xs {
			str(x)
		}
	}
	flag := func(b bool) {
		if b {
			body.num(1)
		} else {
			body.num(0)
		}
	}
	module := func(m *Module) {
		flag(m != nil)
		if m != nil {
			str(m.Path)
			str(m.Version)
			str(m.Dir)
			str(m.GoVersion)
			flag(m.Main)
		}
	}
	body.num(len(pkgs))
	for _, p := range pkgs {
		str(p.ID)
		str(p.Name)
		str(p.Dir)
		strs(p.GoFiles)
		strs(p.CgoFiles)
		strs(p.SFiles)
		strs(p.SysoFiles)
		strs(p.TestGoFiles)
		strs(p.XTestGoFiles)
		strs(p.Imports)
		keys := slices.Sorted(maps.Keys(p.ImportMap))
		body.num(len(keys))
		for _, k := range keys {
			str(k)
			str(p.ImportMap[k])
		}
		str(p.ForTest)
		flag(p.DepOnly)
		flag(p.Standard)
		module(p.Module)
		if p.Module != nil {
			module(p.Module.Replace)
		}
		flag(p.Error != nil)
		if p.Error != nil {
			str(p.Error.Err)
		}
	}
	head := &encoder{}
	head.num(len(table))
	for _, s := range table {
		head.str(s)
	}
	b, err := body.bytes()
	if err != nil {
		return nil, err
	}
	h, err := head.bytes()
	return append(h, b...), err
}

func decodePackages(raw []byte) ([]*Package, bool) {
	d := &decoder{b: raw}
	n := d.num()
	if d.bad || n > len(d.b) {
		return nil, false
	}
	table := make([]string, n)
	for i := range table {
		table[i] = d.str()
	}
	str := func() string {
		i := d.num()
		if i < 0 || i >= len(table) {
			d.bad = true
			return ""
		}
		return table[i]
	}
	strs := func() []string {
		n := d.num()
		if d.bad || n > len(d.b) {
			d.bad = true
			return nil
		}
		if n == 0 {
			return nil
		}
		out := make([]string, n)
		for i := range out {
			out[i] = str()
		}
		return out
	}
	flag := func() bool { return d.num() == 1 }
	module := func() *Module {
		if !flag() {
			return nil
		}
		return &Module{Path: str(), Version: str(), Dir: str(), GoVersion: str(), Main: flag()}
	}
	count := d.num()
	if d.bad || count > len(d.b) {
		return nil, false
	}
	pkgs := make([]*Package, count)
	for i := range pkgs {
		p := &Package{ID: str(), Name: str(), Dir: str(), GoFiles: strs(), CgoFiles: strs(), SFiles: strs(), SysoFiles: strs(), TestGoFiles: strs(), XTestGoFiles: strs(), Imports: strs()}
		if m := d.num(); m > 0 && m <= len(d.b) {
			p.ImportMap = make(map[string]string, m)
			for range m {
				k := str()
				p.ImportMap[k] = str()
			}
		}
		p.ForTest, p.DepOnly, p.Standard = str(), flag(), flag()
		if p.Module = module(); p.Module != nil {
			p.Module.Replace = module()
		}
		if flag() {
			p.Error = &struct{ Err string }{str()}
		}
		pkgs[i] = p
		if d.bad {
			return nil, false
		}
	}
	return pkgs, len(d.b) == 0
}
