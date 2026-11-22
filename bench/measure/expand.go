package measure

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

func (s *Suite) expand(lookup func(string) (string, bool)) error {
	var unset []string
	ex := func(v string) string {
		return os.Expand(v, func(name string) string {
			if name == "$" {
				return "$"
			}
			val, ok := lookup(name)
			if !ok && !slices.Contains(unset, name) {
				unset = append(unset, name)
			}
			return val
		})
	}
	all := func(vs []string) {
		for i := range vs {
			vs[i] = ex(vs[i])
		}
	}
	s.Name, s.Dir, s.CPUs, s.Memory = ex(s.Name), ex(s.Dir), ex(s.CPUs), ex(s.Memory)
	all(s.Env)
	all(s.CPUSets)
	for i := range s.Commands {
		c := &s.Commands[i]
		c.Name, c.Tier = ex(c.Name), ex(c.Tier)
		all(c.Argv)
		all(c.Reset)
		all(c.ResetCmd)
	}
	if len(unset) > 0 {
		return fmt.Errorf("unset environment variables: %s", strings.Join(unset, ", "))
	}
	return nil
}
