package regexp

func MustCompile(s string) string { return s }

func Compile(s string) (string, error) { return s, nil }
