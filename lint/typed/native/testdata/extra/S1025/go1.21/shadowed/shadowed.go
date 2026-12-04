package shadowed

import "fmt"

type local struct{}

func (local) Sprintf(string, ...any) string { return "" }

func shadow(s string) []string {
	out := []string{fmt.Sprintf("%s", s)}
	{
		fmt := local{}
		out = append(out, fmt.Sprintf("%s", s))
	}
	return out
}

func param(fmt local, s string) string { return fmt.Sprintf("%s", s) }
