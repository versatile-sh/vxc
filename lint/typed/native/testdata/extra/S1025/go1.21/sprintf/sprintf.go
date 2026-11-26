package sprintf

import (
	"fmt"
	"reflect"
	"time"
)

type S string
type B []byte
type MyByte byte
type MB []MyByte
type Str struct{}

func (Str) String() string { return "" }

type Fmt struct{}

func (Fmt) String() string                { return "" }
func (Fmt) Format(f fmt.State, verb rune) {}

type PFmt struct{}

func (*PFmt) Format(f fmt.State, verb rune) {}

type Alias = string

func g[T ~string](t T, u fmt.Stringer, e error) []string {
	return []string{fmt.Sprintf("%s", t), fmt.Sprintf("%s", u), fmt.Sprintf("%s", e)}
}

func all(s string, ss S, b B, mb MB, st Str, p *Str, f Fmt, pf *PFmt, a Alias, d time.Duration, v reflect.Value) []string {
	const pct = "%s"
	return []string{
		fmt.Sprintf("%s", s),
		fmt.Sprintf("%s", ss),
		fmt.Sprintf("%s", b),
		fmt.Sprintf("%s", mb),
		fmt.Sprintf("%s", st),
		fmt.Sprintf("%s", p),
		fmt.Sprintf("%s", f),
		fmt.Sprintf("%s", pf),
		fmt.Sprintf("%s", a),
		fmt.Sprintf("%s", d),
		fmt.Sprintf("%s", v),
		fmt.Sprintf(pct, s),
		fmt.Sprintf("%s"+"", s),
		fmt.Sprintf("%v", s),
		fmt.Sprintf("%s %s", s, s),
		fmt.Sprintf("%s", (s)),
		fmt.Sprintf("%s", []string{"a"}[0]),
		fmt.Sprintf("%s", func() string { return s }()),
		fmt.Sprintf("%s", s+s),
	}
}

func variadic(args ...any) string { return fmt.Sprintf("%s", args...) }
