package shapes

import (
	"bytes"
	"strings"
	str "strings"

	fake "example.com/strings"
)

const minus = -1

func Replace(s, old, new string, n int) string { return s }

func calls(s string, b []byte, r *strings.Replacer) {
	_ = strings.Replace(s, "a", "b", -1)
	_ = strings.Replace(s, "a", "b", -1 /* all */)
	_ = strings.Replace(s, "a", "b", (-1))
	_ = strings.Replace(s, "a", "b", -(1))
	_ = strings.Replace(s, "a", "b", -0x1)
	_ = strings.Replace(s, "a", "b", minus)
	_ = strings.Replace(s, "a", "b", 1)
	_ = strings.Replace(s, "a", "b", +1)
	_ = strings.Replace(s, "a", "b", - -1)
	_ = (strings.Replace)(s, "a", "b", -1)
	_ = strings.SplitN(s, ",", -1)
	_ = strings.SplitAfterN(s, ",", -1)
	_ = strings.ReplaceAll(s, "a", "b")
	_ = bytes.Replace(b, b, b, -1)
	_ = bytes.SplitN(b, b, -1)
	_ = bytes.SplitAfterN(b, b, -1)
	_ = str.Replace(s, "a", "b", -1)
	_ = fake.Replace(s, "a", "b", -1)
	_ = Replace(s, "a", "b", -1)
	_ = r.Replace(s)
	f := strings.Replace
	_ = f(s, "a", "b", -1)
	_ = strings.Replace(
		s,
		"a",
		"b",
		-1,
	)
	_ = strings.SplitN(strings.Replace(s, "a", "b", -1), ",", -1)
}
