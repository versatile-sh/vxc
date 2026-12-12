package app

import (
	"context"
	"os"
	"path/filepath"
	"slices"

	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/build"
)

func nativeBuild(ctx context.Context, dst string, pkgs []*load.Package) []*load.Package {
	var left []*load.Package
	for _, p := range pkgs {
		if !buildNative(ctx, dst, p) {
			left = append(left, p)
		}
	}
	return left
}

func buildNative(ctx context.Context, dst string, p *load.Package) bool {
	if p.Module == nil || p.Err != nil || len(p.EmbedFiles)+len(p.TestEmbedFiles)+len(p.XTestEmbeds) > 0 {
		return false
	}
	work, err := os.MkdirTemp(dst, ".native-")
	if err != nil {
		return false
	}
	defer os.RemoveAll(work)
	bin := filepath.Join(work, execName(p.ImportPath)+".test")
	req := build.Request{
		Package: build.Package{
			ImportPath: p.ImportPath, Dir: p.Dir, ModulePath: p.Module.Path, GoVersion: p.Module.GoVersion,
			GoFiles: p.GoFiles, TestGoFiles: p.TestGoFiles, XTestGoFiles: p.XTestGoFiles,
			OtherFiles: slices.Concat(p.CgoFiles, p.SFiles, p.SysoFiles),
		},
		Binary: bin,
		Work:   filepath.Join(work, "w"),
		Env:    os.Environ(),
	}
	if build.Build(ctx, req) != nil {
		return false
	}
	return os.Rename(bin, filepath.Join(dst, execName(p.ImportPath)+".test")) == nil
}
