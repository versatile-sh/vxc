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
// (every byte when it embeds files), whether it imports embed, and its #cgo directives.
type Sums struct {
	Sum, Head cache.Key
	Embeds    bool
	// Cgo holds the #cgo lines of a Go file and, last, its //go:build line.
	Cgo []string
}

// ManifestSalt is the index salt of the sums of the Go files and module files of a typed listing. The memo keeps its
// own indexes: it walks other roots and files, and two walks that share an index drop each other's records.
var ManifestSalt = cache.SumOf([]byte("gocmd manifest v2"))

var listingSalt = cache.SumOf([]byte("gocmd listing v1"))

// ContentSalt is the index salt of the sums of every file under a root, for the commands that compile.
var ContentSalt = cache.SumOf([]byte("gocmd content v2"))

const sumsSize = 2*sha256.Size + 1

// FileSums returns the sums of file, read and parsed only when its stat does not match the index of r, which may be
// nil, and the probe that tells whether the file settled.
func FileSums(r *cache.Run, fset *token.FileSet, file string) (Sums, cache.Probe, error) {
	var p cache.Probe
	if r != nil {
		p = r.Probe(file)
		if p.Known {
			if v, ok := r.Get(&p); ok && len(v) >= sumsSize {
				return decodeSums(v), p, nil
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
	head, embeds, cgo := header(fset, file, data)
	s := Sums{Sum: sha256.Sum256(data), Head: sha256.Sum256(head), Embeds: embeds}
	if cgo {
		s.Cgo = cgoLines(data)
	}
	if r != nil {
		r.Read(&p, data)
		r.Get(&p)
		r.Put(&p, encodeSums(s))
	}
	return s, p, nil
}

func encodeSums(s Sums) []byte {
	v := append(append(make([]byte, 0, sumsSize), s.Sum[:]...), s.Head[:]...)
	if s.Embeds {
		v = append(v, 1)
	} else {
		v = append(v, 0)
	}
	return append(v, strings.Join(s.Cgo, "\x00")...)
}

func decodeSums(v []byte) Sums {
	s := Sums{Sum: cache.Key(v[:sha256.Size]), Head: cache.Key(v[sha256.Size : 2*sha256.Size]), Embeds: v[2*sha256.Size] == 1}
	if rest := v[sumsSize:]; len(rest) > 0 {
		s.Cgo = strings.Split(string(rest), "\x00")
	}
	return s
}

func header(fset *token.FileSet, name string, src []byte) (head []byte, embeds, cgo bool) {
	if !strings.HasSuffix(name, ".go") {
		return src, false, false
	}
	f, err := parser.ParseFile(fset, name, src, parser.ImportsOnly)
	if err != nil {
		return src, false, true
	}
	for _, imp := range f.Imports {
		switch path, _ := strconv.Unquote(imp.Path.Value); path {
		case "embed":
			embeds = true
		case "C":
			cgo = true
		}
	}
	if embeds {
		return src, true, cgo
	}
	end := f.Name.End()
	if n := len(f.Decls); n > 0 {
		end = f.Decls[n-1].End()
	}
	return src[:end-f.FileStart], false, cgo
}
