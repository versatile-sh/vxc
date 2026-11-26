package goconstquote

func A() []string {
	return []string{
		"a\nb", // want `string "a\\nb" has 3 occurrences, make it a constant`
		"a\nb",
		"a\nb",
		"has `tick`", // want "string has `tick` has 3 occurrences, make it a constant"
		"has `tick`",
		"has `tick`",
	}
}
