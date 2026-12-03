package typed

import "slices"

// cgoFiles reuses the ordinary package's generated cgo sources for a foreign
// test variant and keeps that variant's own import graph.
func (g *graph) cgoFiles(compiled map[string][]string, p *Package) []string {
	if files := compiled[p.ID]; len(files) != 0 {
		return files
	}
	path := p.Path()
	if p.ForTest == "" || p.ForTest == path || !p.DepOnly || p.Name == "main" || p.Error != nil {
		return nil
	}
	if !goBackedCompiler(g.opts.Loader) {
		return nil
	}
	original := g.byID[path]
	if original == nil || original.pkg.Error != nil || p.Dir != original.pkg.Dir || p.Name != original.pkg.Name ||
		!slices.Equal(p.GoFiles, original.pkg.GoFiles) || !slices.Equal(p.CgoFiles, original.pkg.CgoFiles) {
		return nil
	}
	return compiled[path]
}

func goBackedCompiler(loader Loader) bool {
	switch loader := loader.(type) {
	case CachedList:
		return goBackedCompiler(loader.List)
	case *CachedList:
		return goBackedCompiler(loader.List)
	case GoList, *GoList, KitLoad, *KitLoad:
		return true
	default:
		return false
	}
}
