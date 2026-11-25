package shapes

import (
	"regexp"
	re "regexp"

	fake "example.com/regexp"
)

const pattern = "\\d+"

func calls() {
	_ = regexp.MustCompile("\\d+")
	_, _ = regexp.Compile("\\w\\s")
	_ = regexp.MustCompile(("\\d+"))
	_ = (regexp.MustCompile)("\\d+")
	_ = re.MustCompile("\\.")
	_ = regexp.MustCompile(`\d+`)
	_ = regexp.MustCompile("\\d\n")
	_ = regexp.MustCompile("\\d`")
	_ = regexp.MustCompile("abc")
	_ = regexp.MustCompile("\\\\")
	_ = regexp.MustCompile("\\")
	_ = regexp.MustCompile("\\d" + "x")
	_ = regexp.MustCompile(pattern)
	_ = regexp.MustCompile("a\\")
	_ = regexp.MustCompile("\\\\\\d")
	_ = regexp.MustCompile("\x41\\d")
	_ = regexp.QuoteMeta("\\d")
	f := regexp.MustCompile
	_ = f("\\d+")
	_ = fake.MustCompile("\\d+")
	_, _ = fake.Compile("\\d+")
	_ = regexp.MustCompile("\\d+").FindString("\\d")
}
