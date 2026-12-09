package typed

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"slices"
)

var readsGoMod = []string{"gomoddirectives", "gomodguard", "gomodguard_v2"}

func goModSalt(pkgs []*Package, as []Analyzer) string {
	if !slices.ContainsFunc(as, func(a Analyzer) bool { return slices.Contains(readsGoMod, a.Name) }) {
		return ""
	}
	var dirs []string
	for _, p := range pkgs {
		if m := p.Module; m != nil && m.Main && m.Dir != "" {
			dirs = append(dirs, m.Dir)
		}
	}
	slices.Sort(dirs)
	var b bytes.Buffer
	for _, d := range slices.Compact(dirs) {
		src, _ := os.ReadFile(filepath.Join(d, "go.mod"))
		write(&b, d, string(src))
	}
	sum := sha256.Sum256(b.Bytes())
	return hex.EncodeToString(sum[:])
}
