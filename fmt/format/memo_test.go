package format

import (
	"context"
	"testing"

	"github.com/versatile-sh/vxc/fmt/gomod"
)

func TestFileWithIgnoresAMemoLeftByAnotherFile(t *testing.T) {
	proj, err := gomod.Load(gomod.Env{}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	p := &Pipeline{GoFmt: &GoFmt{}, GoFumpt: &GoFumpt{}, Project: proj, TokenCheck: true}
	src := []byte("package p\nfunc  f( ) {}\n")
	c := &Checker{}
	c.memo = cleanMemo{data: &src[0], n: len(src), clean: true}
	res, err := p.FileWith(context.Background(), c, "x.go", src, false, false)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Changed {
		t.Fatalf("a stale memo made %q look formatted", src)
	}
}
