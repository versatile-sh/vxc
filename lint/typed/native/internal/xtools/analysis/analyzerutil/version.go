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

// FileGoVersion returns the effective Go version of the file (e.g. "go1.24") and whether it is known.
// The version is unknown when the type checker recorded no valid version for the file.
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

// FileUsesGoVersion reports whether the file may use features of the given Go version (e.g. "go1.24").
// It returns false when version information is not available.
func FileUsesGoVersion(pass *analysis.Pass, file *ast.File, version string) bool {
	fileVersion, known := FileGoVersion(pass, file)
	return known && !versions.Before(fileVersion, version)
}
