package golang

import (
	"bytes"
	"go/build"
	"io"
	"maps"
	"slices"
	"testing"
)

var headers = []string{
	"package p\n",
	"",
	"// hi\n//go:build windows\n",
	"//go:build linux\n\npackage p\n",
	"//go:build !linux\n\npackage p\n",
	"//go:build linux && amd64\n\npackage p\n",
	"//go:build (windows || darwin) && !cgo\n\npackage p\n",
	"//go:build unix\n\npackage p\n",
	"//go:build boringcrypto\n\npackage p\n",
	"//go:build cgo\n\npackage p\n",
	"//go:build go1.5\n\npackage p\n",
	"//go:build go1.99\n\npackage p\n",
	"//go:build gc\n\npackage p\n",
	"//go:build foo\n\npackage p\n",
	"//go:build goexperiment.swissmap\n\npackage p\n",
	"//go:build ignore\n",
	"//go:build  linux  \n\npackage p",
	"//go:buildx linux\n\npackage p\n",
	"//go:build linux\r\n\r\npackage p\r\n",
	"//go:build windows\npackage p\n",
	"// Copyright\n\n//go:build windows\n\npackage p\n",
	"/* x */\n//go:build windows\n\npackage p\n",
	"/*\n//go:build windows\n*/\npackage p\n",
	"/* x\n*/ //go:build windows\n\npackage p\n",
	"//go:build windows\n/* unterminated\n",
	"\xef\xbb\xbf//go:build windows\n\npackage p\n",
	"package p\n//go:build windows\nimport \"C\"\n",
	"//go:build a\n//go:build b\n\npackage p\n",
	"//go:build (\n\npackage p\n",
	"//go:build\n\npackage p\n",
	"// +build linux\n\npackage p\n",
	"// +build !linux\n\npackage p\n",
	"// +build linux,amd64 darwin\n// +build !cgo\n\npackage p\n",
	"// +build ignore\n\n// Package p.\npackage p\n",
	"// +build ignore\npackage p\n",
	"// +build (\n\npackage p\n",
	"//+build ignore\n\npackage p\n",
	"// +build linux\n//go:build windows\n\npackage p\n",
	"\n\n// +build windows\n\n\npackage p\n",
}

func contexts() []build.Context {
	var out []build.Context
	for _, c := range [][2]string{{"linux", "amd64"}, {"windows", "arm64"}, {"android", "arm"}, {"illumos", "amd64"}, {"ios", "arm64"}, {"js", "wasm"}, {"darwin", "arm64"}} {
		ctx := build.Default
		ctx.GOOS, ctx.GOARCH = c[0], c[1]
		ctx.CgoEnabled = c[0] == "linux" || c[0] == "darwin"
		ctx.BuildTags = []string{"foo"}
		out = append(out, ctx)
	}
	return out
}

func names() []string {
	out := []string{"a.go", "linux.go", "a_b.go", "a_test.go", "a_linux_test.go", "a_unknown.go", "a_linux_unknown.go", "a_amd64_linux.go", "_x_linux.go", ".x.go", "a.b_linux.go"}
	for _, os := range slices.Sorted(maps.Keys(knownOS)) {
		out = append(out, "a_"+os+".go", "a_"+os+"_test.go")
		for _, arch := range slices.Sorted(maps.Keys(knownArch)) {
			out = append(out, "a_"+os+"_"+arch+".go", "a_"+os+"_"+arch+"_test.go")
		}
	}
	for _, arch := range slices.Sorted(maps.Keys(knownArch)) {
		out = append(out, "a_"+arch+".go", "a_"+arch+"_test.go")
	}
	return out
}

func TestDecisionEqualsBuildMatchFile(t *testing.T) {
	for _, ctx := range contexts() {
		for _, name := range names() {
			for _, h := range headers {
				if name != "a_linux.go" && name != "a_windows_arm64.go" && name != "a.go" && h != headers[0] {
					continue
				}
				theirs := ctx
				theirs.OpenFile = func(string) (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader([]byte(h))), nil }
				want, wantErr := theirs.MatchFile("/x", name)
				got, gotErr := decide(&ctx, name, []byte(h))
				if got != want || (gotErr != nil) != (wantErr != nil) {
					t.Fatalf("%s/%s %s %q: got %v,%v want %v,%v", ctx.GOOS, ctx.GOARCH, name, h, got, gotErr, want, wantErr)
				}
				if wantErr != nil && wantErr.Error() != name+": "+gotErr.Error() {
					t.Fatalf("error text: got %q want %q", gotErr, wantErr)
				}
			}
		}
	}
}

func decide(ctx *build.Context, name string, src []byte) (bool, error) {
	if ignoredNameFor(name) || !goodName(ctx, name) {
		return false, nil
	}
	return goodHeader(ctx, src)
}

func ignoredNameFor(name string) bool {
	return ignoredName(name) || !bytes.HasSuffix([]byte(name), []byte(".go"))
}
