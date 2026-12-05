package gocmd

import (
	"crypto/sha256"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/versatile-sh/vxc/kit/cache"
)

// Sums is what a manifest keeps of one file: the hash of its bytes, of the header go list reads without compiling
// (every byte when it embeds files), and whether it imports embed.
type Sums struct {
	Sum, Head cache.Key
	Embeds    bool
}

// ManifestSalt is the index salt of the sums of the files go list reads, shared by every manifest over a root.
var ManifestSalt = cache.SumOf([]byte("gocmd manifest v1"))

// ContentSalt is the index salt of the sums of every file under a root, for the commands that compile.
var ContentSalt = cache.SumOf([]byte("gocmd content v1"))

const sumsSize = 2*sha256.Size + 1

// FileSums returns the sums of file, read and parsed only when its stat does not match the index of r, which may be
// nil, and the probe that tells whether the file settled.
func FileSums(r *cache.Run, fset *token.FileSet, file string) (Sums, cache.Probe, error) {
	var p cache.Probe
	if r != nil {
		p = r.Probe(file)
		if p.Known {
			if v, ok := r.Get(&p); ok && len(v) == sumsSize {
				return Sums{cache.Key(v[:sha256.Size]), cache.Key(v[sha256.Size : 2*sha256.Size]), v[2*sha256.Size] == 1}, p, nil
			}
		}
	}
	var data []byte
	var err error
	if r != nil {
		data, err = r.ReadFile(&p)
	} else {
		data, err = os.ReadFile(filepath.Clean(file))
	}
	if err != nil {
		return Sums{}, p, err
	}
	head, embeds := header(fset, file, data)
	s := Sums{Sum: sha256.Sum256(data), Head: sha256.Sum256(head), Embeds: embeds}
	if r != nil {
		r.Read(&p, data)
		r.Get(&p)
		v := append(append(s.Sum[:], s.Head[:]...), 0)
		if embeds {
			v[2*sha256.Size] = 1
		}
		r.Put(&p, v)
	}
	return s, p, nil
}

func header(fset *token.FileSet, name string, src []byte) ([]byte, bool) {
	if !strings.HasSuffix(name, ".go") {
		return src, false
	}
	f, err := parser.ParseFile(fset, name, src, parser.ImportsOnly)
	if err != nil {
		return src, false
	}
	for _, imp := range f.Imports {
		if path, _ := strconv.Unquote(imp.Path.Value); path == "embed" {
			return src, true
		}
	}
	end := f.Name.End()
	if n := len(f.Decls); n > 0 {
		end = f.Decls[n-1].End()
	}
	return src[:end-f.FileStart], false
}
