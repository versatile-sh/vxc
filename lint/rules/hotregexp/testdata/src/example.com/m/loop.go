package m

import (
	"regexp"
	re2 "regexp"
	"sync"
)

var word = regexp.MustCompile(`^\w+$`)

var lazy = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`^v\d+$`) })

func lines(ls []string) int {
	n := 0
	for _, l := range ls {
		if regexp.MustCompile(`^(\d+):`).MatchString(l) { // want `regexp.MustCompile in a loop compiles the same constant pattern`
			n++
		}
		if ok, _ := re2.MatchString("^#"+"!", l); ok { // want `regexp.MatchString in a loop`
			n++
		}
	}
	for i := 0; regexp.MustCompile(`x`).MatchString(ls[i]); i++ { // want `regexp.MustCompile in a loop`
	}
	return n
}

func userPatterns(ps []string) []*regexp.Regexp {
	var out []*regexp.Regexp
	for _, p := range ps {
		out = append(out, regexp.MustCompile(p))
	}
	return out
}

func outside(s string) bool {
	re := regexp.MustCompile(`^a`)
	for range 3 {
		_ = re.MatchString(s)
	}
	for _, m := range regexp.MustCompile(`b`).FindAllString(s, -1) {
		_ = m
	}
	return word.MatchString(s) && lazy().MatchString(s)
}

func closure(ls []string) {
	for range ls {
		f := func() *regexp.Regexp { return regexp.MustCompile(`c`) }
		_ = f
	}
}

func shadow(ls []string) {
	regexp := struct{ MustCompile func(string) int }{}
	for range ls {
		_ = regexp.MustCompile(`d`)
	}
}

type T struct{}

func (T) Method(s string) bool {
	return word.MatchString(s) // want `MatchString on a package-level regexp in the hot function T.Method`
}

func (*T) Ptr(s string) bool {
	return lazy().MatchString(s)
}

func hotFunc(s string) bool {
	f := func() bool { return lazy().MatchString(s) } // want `MatchString on a package-level regexp in the hot function hotFunc`
	return f() && regexp.QuoteMeta(s) != ""           // want `regexp.QuoteMeta in the hot function hotFunc`
}
