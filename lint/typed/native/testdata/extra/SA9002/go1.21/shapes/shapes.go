package shapes

import (
	"io/fs"
	"os"
)

type mode = os.FileMode

type own os.FileMode

func use(...any) {}

func modes() {
	_ = os.Chmod("x", 644)
	_ = os.Chmod("x", 0644)
	_ = os.Chmod("x", 0o644)
	_ = os.Chmod("x", (644))
	_ = os.Chmod("x", 755)
	_ = os.Chmod("x", 777)
	_ = os.Chmod("x", 800)
	_ = os.Chmod("x", 64)
	_ = os.Chmod("x", 1644)
	_ = os.Chmod("x", 0x1a4)
	_ = os.MkdirAll("x", 700)
	_ = os.WriteFile("x", nil, 600)
	var f func(fs.FileMode)
	f(644)
	var g func(mode)
	g(644)
	var h func(own)
	h(644)
	use(os.FileMode(644))
	use(644)
	_ = func() error { return os.Chmod("x", 640) }
}
