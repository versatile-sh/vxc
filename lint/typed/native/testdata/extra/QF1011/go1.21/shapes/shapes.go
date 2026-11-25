package shapes

import (
	"io"
	"math"

	"example.com/lib"
)

type MyInt int

type A = int

type B = bool

const Y = 1

const TypedY int = 1

func gen() int            { return 0 }
func genA() A             { return 0 }
func genR() io.ReadCloser { return nil }

var top int = 1

var _ io.Reader = io.Reader(nil)

var fn = func() {
	var inLit int = 1
	_ = inLit
}

func decls(x, y int, s []int, m map[string]int, ch chan int) {
	var a int = 1
	var b int = 1.0
	var c float64 = 1
	var d float64 = 1.0
	var e MyInt = 1
	var f int = Y
	var g int = TypedY
	var h int = lib.Untyped
	var i int = lib.Typed
	var j int = lib.V
	var k int = lib.Gen()
	var _ int = gen()
	var l, n int = 1, 2
	var o, p int = 1, 2.0
	var q, r int = gen(), 1
	var (
		t int     = 1
		u float64 = 1
		v string  = "x"
	)
	var w rune = 'a'
	var z int32 = 'a'
	var bb byte = 1
	var cc bool = x == y
	var dd B = x == y
	var ee error = nil
	var ff A = 1
	var gg A = gen()
	var hh int = genA()
	var ii io.ReadCloser = genR()
	var jj io.Reader = genR()
	var kk complex128 = 1i
	var ll float64 = math.Pi
	var mm uint8 = (Y + Y) / 2
	var nn int = (Y + Y) / 2
	var oo int = 1 << x
	var pp bool = true
	var qq []int = s
	var rr = 1
	var ss int
	var tt string = "a" + "b"
	var uu int = len(s)
	var vv int = len("abc")
	var ww int = m["k"]
	var xx int = <-ch
	var yy *int = &x
	var zz func() = func() {}
	var aaa struct{} = struct{}{}
	var bbb any = x
	var ccc int = int(1)
	var ddd float64 = float64(x)
	var eee int = (1)
	var fff int = unsafeLike()
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a, b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, t, u, v
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = w, z, bb, cc, dd, ee, ff, gg, hh, ii, jj, kk, ll, mm, nn, oo, pp, qq, rr, ss
	_, _, _, _, _, _, _, _, _, _, _, _, _ = tt, uu, vv, ww, xx, yy, zz, aaa, bbb, ccc, ddd, eee, fff
	func() {
		var nested int = 1
		_ = nested
	}()
	{
		type int = string
		var shadow int = "x"
		_ = shadow
	}
	{
		type float64 int
		var shadow float64 = 1
		_ = shadow
	}
}

func unsafeLike() int { return 0 }

func generic[T any](v T) {
	var t T = v
	var n int = 1
	var p *T = &v
	_, _, _ = t, n, p
}

type S struct{}

func (S) method() {
	var x int = 1
	_ = x
}
