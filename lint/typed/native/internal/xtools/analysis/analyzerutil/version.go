// Code generated from golang.org/x/tools@v0.53.0/internal/analysis/analyzerutil/version.go; DO NOT EDIT.

// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package analyzerutil

import (
	"go/ast"
	"strings"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/xtools/packagepath"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/xtools/stdlib"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/xtools/versions"
	"golang.org/x/tools/go/analysis"
)

func FileGoVersion(pass *analysis.Pass, file *ast.File) (version string, known bool) {
	fileVersion := pass.TypesInfo.FileVersions[file]
	if fileVersion == "" || !versions.IsValid(fileVersion) {
		return "", false
	}

	pkgpath := pass.Pkg.Path()
	if packagepath.MaybeStdPackage(pkgpath) &&
		stdlib.IsBootstrapPackage(pkgpath) &&
		!strings.HasSuffix(pass.Fset.File(file.Pos()).Name(), "_test.go") {
		fileVersion = stdlib.BootstrapVersion.String()
	}

	return fileVersion, true
}

func FileUsesGoVersion(pass *analysis.Pass, file *ast.File, version string) bool {
	fileVersion, known := FileGoVersion(pass, file)
	return known && !versions.Before(fileVersion, version)
}
