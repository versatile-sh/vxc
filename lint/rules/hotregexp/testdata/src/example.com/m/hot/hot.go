package hot

import "regexp"

var (
	name  = regexp.MustCompile(`^[a-z]+$`)
	plain = "x"
)

func Check(s string) bool {
	return name.MatchString(s) && plain != "" // want `MatchString on a package-level regexp in the hot function Check`
}

func Compile(p string) *regexp.Regexp {
	return regexp.MustCompile(p) // want `regexp.MustCompile in the hot function Compile`
}
