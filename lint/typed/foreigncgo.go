package typed

import "slices"

// cgoFiles keeps the imports of a foreign test variant while reusing only the
// generated sources of its ordinary package. Go's recompileForTest copies the
// package's source lists and redirects imports to the packages under test.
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
