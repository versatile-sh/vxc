package load

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const cacheMagic = "vxc-load-1"

func (l *loader) cacheFile(p *Package) string {
	if l.cfg.CacheDir == "" || p.root || !l.immutable(p.Dir) {
		return ""
	}
	key := strings.Join([]string{cacheMagic, p.Dir, l.cfg.GoVersion, l.ctx.GOOS, l.ctx.GOARCH, strconv.FormatBool(l.ctx.CgoEnabled),
		strings.Join(l.ctx.BuildTags, ","), strings.Join(l.ctx.ToolTags, ","), strings.Join(l.ctx.ReleaseTags, ",")}, "\x00")
	sum := sha256.Sum256([]byte(key))
	h := hex.EncodeToString(sum[:])
	return filepath.Join(l.cfg.CacheDir, h[:2], h[2:])
}

func (l *loader) immutable(dir string) bool {
	under := func(root string) bool {
		return root != "" && strings.HasPrefix(dir, root+string(filepath.Separator))
	}
	return under(filepath.Join(l.cfg.GOROOT, "src")) || under(l.cfg.GOMODCACHE) && !under(filepath.Join(l.cfg.GOMODCACHE, "cache"))
}

func writeCache(file string, p *Package, info *sourceInfo) {
	errText := ""
	if p.Err != nil {
		errText = p.Err.Error()
	}
	noGo := ""
	if info.noGo {
		noGo = "1"
	}
	fields := []string{cacheMagic, p.Name, strconv.Quote(errText), noGo}
	for _, list := range [][]string{p.GoFiles, p.CgoFiles, p.TestGoFiles, p.XTestGoFiles, p.EmbedFiles, info.imports, info.testImports, info.xtestImports} {
		fields = append(fields, strings.Join(list, "\x00"))
	}
	if os.MkdirAll(filepath.Dir(file), 0o750) != nil {
		return
	}
	tmp, err := os.CreateTemp(filepath.Dir(file), "tmp-")
	if err != nil {
		return
	}
	_, err = tmp.WriteString(strings.Join(fields, "\n"))
	err = errors.Join(err, tmp.Close())
	if err != nil || os.Rename(tmp.Name(), file) != nil {
		_ = os.Remove(tmp.Name())
	}
}

func readCache(file string, p *Package) (*sourceInfo, bool) {
	data, err := os.ReadFile(filepath.Clean(file))
	if err != nil {
		return nil, false
	}
	f := strings.Split(string(data), "\n")
	if len(f) != 12 || f[0] != cacheMagic {
		return nil, false
	}
	errText, err := strconv.Unquote(f[2])
	if err != nil {
		return nil, false
	}
	list := func(s string) []string {
		if s == "" {
			return nil
		}
		return strings.Split(s, "\x00")
	}
	p.Name = f[1]
	if errText != "" {
		p.Err = errors.New(errText)
	}
	p.GoFiles, p.CgoFiles, p.TestGoFiles, p.XTestGoFiles, p.EmbedFiles = list(f[4]), list(f[5]), list(f[6]), list(f[7]), list(f[8])
	p.Cgo = len(p.CgoFiles) > 0
	return &sourceInfo{noGo: f[3] == "1", imports: list(f[9]), testImports: list(f[10]), xtestImports: list(f[11])}, true
}
