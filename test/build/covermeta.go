package build

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// MetaFilesName is the file go test places in a coverage directory to name the meta-data of packages the test binary does not link.
const MetaFilesName = "metafiles.txt"

type metaCollection struct {
	ImportPaths       []string
	MetaFileFragments []string
}

// CoverPackage is a package -coverpkg selects: the files go instruments and the names the cover tool records.
type CoverPackage struct {
	ImportPath, Name, Dir, ModulePath string
	GoFiles                           []string
}

// WriteCoverMeta runs the cover tool over each package for its meta-data only and writes the metafiles.txt that lets a test
// binary count statements of packages it does not link; it returns the file's directory.
func WriteCoverMeta(ctx context.Context, toolDir string, env []string, mode, work string, pkgs []CoverPackage) (string, error) {
	if err := os.MkdirAll(work, 0o750); err != nil {
		return "", err
	}
	collection := metaCollection{}
	for _, p := range pkgs {
		if len(p.GoFiles) == 0 {
			continue
		}
		frag, err := emitMeta(ctx, filepath.Join(toolDir, "cover"), env, mode, work, p)
		if err != nil {
			return "", err
		}
		if fi, err := os.Stat(frag); err != nil || fi.Size() == 0 {
			continue
		}
		collection.ImportPaths = append(collection.ImportPaths, p.ImportPath)
		collection.MetaFileFragments = append(collection.MetaFileFragments, frag)
	}
	data, err := json.Marshal(collection)
	if err != nil {
		return "", err
	}
	return work, os.WriteFile(filepath.Join(work, MetaFilesName), append(data, '\n'), 0o600)
}

// CoverMetaSum is one hash over what WriteCoverMeta wrote into dir: the covered packages and the blocks of each.
func CoverMetaSum(dir string) (string, error) {
	raw, err := os.ReadFile(filepath.Clean(filepath.Join(dir, MetaFilesName)))
	if err != nil {
		return "", err
	}
	var all metaCollection
	if err := json.Unmarshal(raw, &all); err != nil {
		return "", err
	}
	h := sha256.New()
	for i, path := range all.ImportPaths {
		frag, err := os.ReadFile(all.MetaFileFragments[i])
		if err != nil {
			return "", err
		}
		fmt.Fprintf(h, "%s %d\x00%s", path, len(frag), frag)
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

func emitMeta(ctx context.Context, tool string, env []string, mode, work string, p CoverPackage) (string, error) {
	sum := sha256.Sum256([]byte(p.ImportPath))
	tag := fmt.Sprintf("%x", sum[:8])
	dir := filepath.Join(work, tag)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return "", err
	}
	frag := filepath.Join(dir, fmt.Sprintf("covmeta.%x", sum))
	cfg := coverPkgConfig{OutConfig: filepath.Join(dir, "coveragecfg"), PkgPath: p.ImportPath, PkgName: p.Name, Granularity: "perblock", ModulePath: p.ModulePath, EmitMetaFile: frag}
	data, err := json.Marshal(cfg)
	if err != nil {
		return "", err
	}
	out := []string{filepath.Join(dir, "covervars.go")}
	files := make([]string, len(p.GoFiles))
	for i, f := range p.GoFiles {
		files[i] = filepath.Join(p.Dir, f)
		out = append(out, filepath.Join(dir, strings.TrimSuffix(f, ".go")+".cover.go"))
	}
	pkgcfg, list := filepath.Join(dir, "pkgcfg.txt"), filepath.Join(dir, "coveroutfiles.txt")
	if err := os.WriteFile(pkgcfg, append(data, '\n'), 0o600); err != nil {
		return "", err
	}
	if err := os.WriteFile(list, []byte(strings.Join(out, "\n")+"\n"), 0o600); err != nil {
		return "", err
	}
	args := slices.Concat([]string{"-pkgcfg", pkgcfg, "-mode", mode, "-var", fmt.Sprintf("goCover_%x_", sum[:6]), "-outfilelist", list}, files)
	if msg, err := combinedOutput(ctx, tool, dir, env, args); err != nil {
		return "", &CompileError{Package: p.ImportPath, Output: string(msg)}
	}
	return frag, nil
}
