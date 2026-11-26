package sa5008

import (
	"slices"
	"strconv"
)

type tagValues struct {
	key    string
	values []string
}

func parseStructTag(tag string) ([]tagValues, error) {
	var out []tagValues

	for tag != "" {
		i := 0
		for i < len(tag) && tag[i] == ' ' {
			i++
		}
		tag = tag[i:]
		if tag == "" {
			break
		}

		i = 0
		for i < len(tag) && tag[i] > ' ' && tag[i] != ':' && tag[i] != '"' && tag[i] != 0x7f {
			i++
		}
		if i == 0 || i+1 >= len(tag) || tag[i] != ':' || tag[i+1] != '"' {
			break
		}
		name := tag[:i]
		tag = tag[i+1:]

		i = 1
		for i < len(tag) && tag[i] != '"' {
			if tag[i] == '\\' {
				i++
			}
			i++
		}
		if i >= len(tag) {
			break
		}
		qvalue := tag[:i+1]
		tag = tag[i+1:]

		value, err := strconv.Unquote(qvalue)
		if err != nil {
			return nil, err
		}
		at := slices.IndexFunc(out, func(t tagValues) bool { return t.key == name })
		if at < 0 {
			out = append(out, tagValues{key: name})
			at = len(out) - 1
		}
		out[at].values = append(out[at].values, value)
	}
	return out, nil
}
