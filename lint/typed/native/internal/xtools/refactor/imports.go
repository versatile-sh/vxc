// Code generated from golang.org/x/tools@v0.53.0/internal/refactor/imports.go; DO NOT EDIT.

// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package refactor

import (
	"go/ast"
	"go/token"
	"go/types"
	pathpkg "path"
	"strconv"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/xtools/packagepath"
)

func AddImport(info *types.Info, file *ast.File, preferredName, pkgpath, member string, poses ...token.Pos) (prefix string, edits []Edit) {
	fileScope := info.Scopes[file]
	if fileScope == nil {
		panic("no file scope")
	}

	scopes := make([]*types.Scope, len(poses))
	for i, pos := range poses {

		if pos == fileScope.End() && pos > fileScope.Pos() {
			pos--
		}
		scopes[i] = fileScope.Innermost(pos)
		if scopes[i] == nil {
			panic("no enclosing lexical block")
		}
	}

specs:
	for _, spec := range file.Imports {
		pkgname := info.PkgNameOf(spec)
		if pkgname != nil && pkgname.Imported().Path() == pkgpath {
			if preferredName == "_" {

				return "", nil
			}
			name := pkgname.Name()
			prefix, ident := name+".", name
			if name == "." {
				prefix, ident = "", member
			}

			for i, pos := range poses {
				if s, _ := scopes[i].LookupParent(ident, pos); s != fileScope {
					continue specs
				}
			}
			return prefix, nil
		}
	}

	newName := preferredName
	if preferredName != "_" {

		if len(poses) == 0 {
			scopes = []*types.Scope{fileScope}
			poses = []token.Pos{token.NoPos}
		}
		newName = freshName(scopes, poses, preferredName)
		prefix = newName + "."
	}

	if newName == preferredName && newName == pathpkg.Base(pkgpath) {
		newName = ""
	}

	return prefix, AddImportEdits(file, newName, pkgpath)
}

func AddImportEdits(file *ast.File, name, pkgpath string) []Edit {
	newText := strconv.Quote(pkgpath)
	if name != "" {
		newText = name + " " + newText
	}

	var (
		before token.Pos
		decl0  ast.Decl
	)
	if len(file.Decls) > 0 {
		decl0 = file.Decls[0]
		before = decl0.Pos()
		switch decl0 := decl0.(type) {
		case *ast.GenDecl:
			if decl0.Doc != nil {
				before = decl0.Doc.Pos()
			}
		case *ast.FuncDecl:
			if decl0.Doc != nil {
				before = decl0.Doc.Pos()
			}
		}
	} else {
		before = file.FileEnd
	}
	var pos token.Pos
	if gd, ok := decl0.(*ast.GenDecl); ok && gd.Tok == token.IMPORT && gd.Rparen.IsValid() {

		if packagepath.MaybeStdPackage(pkgpath) && len(gd.Specs) > 0 {

			first := gd.Specs[0].(*ast.ImportSpec)
			pos = first.Pos()
			if !packagepath.MaybeStdPackage(first.Path.Value) {
				newText += "\n"
			}
			newText += "\n\t"
		} else {

			pos = gd.Rparen
			newText = "\t" + newText + "\n"
		}
	} else {

		pos = before
		newText = "import " + newText + "\n\n"
	}
	return []Edit{{
		Pos:     pos,
		End:     pos,
		NewText: []byte(newText),
	}}
}
