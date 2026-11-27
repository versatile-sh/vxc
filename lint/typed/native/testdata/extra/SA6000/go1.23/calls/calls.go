package calls

import (
	"encoding/json"
	"iter"
	"regexp"
	"strconv"
	"strings"
)

func loops(xs []string, n int, seq iter.Seq[string]) {
	for _, x := range xs {
		regexp.MatchString("foo", x)
		regexp.MatchString(x, x)
		defer regexp.MatchString("(defer", x)
		go regexp.Match("go", []byte(x))
	}
	for i := range n {
		regexp.MatchString("(range int", strconv.Itoa(i))
	}
	for x := range seq {
		regexp.MatchString("range func", x)
	}
	for i := 0; i < n; i++ {
		func() {
			regexp.MatchString("closure", "")
		}()
	}
	i := 0
again:
	regexp.MatchString("goto", "")
	i++
	if i < n {
		goto again
	}
outer:
	for {
		for {
			if ok, _ := regexp.MatchReader("labeled", strings.NewReader("")); ok {
				break outer
			}
		}
	}
	regexp.MatchString("not a loop", "")
}

func values(n int, re *regexp.Regexp, b []byte, v any) {
	match := regexp.MatchString
	for range n {
		match("func value", "")
	}
	(*regexp.Regexp).FindAll(re, b, 0)
	find := re.FindAllString
	find("", 0)
	re.FindAllIndex(b, 0)
	(*json.Decoder).Decode(json.NewDecoder(nil), 1)
	json.Unmarshal(b, v)
	json.Unmarshal(b, struct{}{})
	var m map[string]int
	json.Unmarshal(b, m)
	json.Unmarshal(b, &m)
}

func phis(c bool, d int) {
	base := 2
	if c {
		base = 37
	}
	strconv.FormatInt(1, base)
	size := 32
	if c {
		size = 64
	}
	strconv.ParseFloat("1", size)
	other := 32
	switch d {
	case 1:
		other = 16
	case 2:
		other = 128
	}
	strconv.ParseFloat("1", other)
	cut := "ab"
	if c {
		cut = "aa"
	}
	strings.TrimLeft("x", cut)
	pattern := "("
	if c {
		pattern = "["
	}
	regexp.MustCompile(pattern)
}

func generic[T ~string | ~[]byte](v T, s string) {
	for range 3 {
		regexp.MatchString("generic", s)
	}
	strings.Trim(s, "\xff")
	strconv.ParseInt(s, 1, 64)
	_ = v
}

func use() {
	generic("x", "y")
	generic([]byte("x"), "y")
}

var initialised = regexp.MustCompile("(package level")

var lazily = func() bool {
	for range 2 {
		regexp.MatchString("in a var func", "")
	}
	return strconv.FormatInt(1, 99) == ""
}()
