package linktool

import (
	"fmt"
	"strings"
)

func applyPatch(patch string, read func(name string) (string, error)) (map[string]string, error) {
	files := map[string]string{}
	name := ""
	var old, now strings.Builder
	flush := func() error {
		if old.Len() == 0 && now.Len() == 0 {
			return nil
		}
		if n := strings.Count(files[name], old.String()); n != 1 || old.Len() == 0 {
			return fmt.Errorf("%s: a change fits at %d places", name, n)
		}
		files[name] = strings.Replace(files[name], old.String(), now.String(), 1)
		old.Reset()
		now.Reset()
		return nil
	}
	for line := range strings.Lines(patch) {
		kind, rest := line[0], line[1:]
		switch {
		case strings.HasPrefix(line, "diff ") || strings.HasPrefix(line, "index ") || strings.HasPrefix(line, "--- "):
			if err := flush(); err != nil {
				return nil, err
			}
		case strings.HasPrefix(line, "+++ "):
			name = strings.TrimPrefix(strings.TrimSpace(line[4:]), "b/")
			content, err := read(name)
			if err != nil {
				return nil, err
			}
			files[name] = content
		case strings.HasPrefix(line, "@@ "):
			if err := flush(); err != nil {
				return nil, err
			}
		case kind == ' ':
			old.WriteString(rest)
			now.WriteString(rest)
		case kind == '-':
			old.WriteString(rest)
		case kind == '+':
			now.WriteString(rest)
		case kind == '\n':
			old.WriteString(line)
			now.WriteString(line)
		default:
			return nil, fmt.Errorf("patch line %q is not understood", line)
		}
	}
	return files, flush()
}
