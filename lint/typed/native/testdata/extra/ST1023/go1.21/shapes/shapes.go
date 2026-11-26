package shapes

import "example.com/lib"

const Y = 1

func gen() int { return 0 }

func decls(x int, s []int) {
	var a int = 1
	var _ int = 1
	var _ int = gen()
	var b, _ int = 1, 2
	var c int = Y
	var d int = lib.Untyped
	var e int = lib.Typed
	var f bool = true
	var g int = (1)
	var h int = 1 << x
	var i int = -1
	var j int = Y + 1
	var k string = "a" + "b"
	var l int = len("abc")
	var m float64 = 1.5
	var n int = gen()
	var o rune = 'a'
	var p int = int(1)
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a, b, c, d, e, f, g, h, i, j, k, l, m, n, o, p
}
