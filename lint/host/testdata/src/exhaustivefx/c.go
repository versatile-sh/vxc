package exhaustivefx

import "exhaustivefx/dep"

func cross(l dep.Level, k dep.Kind) {
	switch l {
	case dep.Low:
	}
	switch k {
	case dep.KA:
	default:
	}
	_ = map[dep.Level]int{dep.Low: 1}
}

func crossAlias(a dep.Alias) {
	switch a {
	case dep.Mid:
	}
}

func bits(f dep.Flag) {
	switch f {
	case dep.F1:
	}
}

func parens(c Color) {
	switch c {
	case Red:
	}
}

func ptrs(s *Shape) {
	switch (*s).(type) {
	case Sq:
	}
}

func typeNil(s Shape) {
	switch s.(type) {
	case Sq, Ci:
	case nil:
	}
}
