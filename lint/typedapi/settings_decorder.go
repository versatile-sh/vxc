package typedapi

import "strings"

// DecorderSettings are the linters.settings.decorder keys of golangci-lint that the hosted decorder reads. The zero
// value is golangci-lint's default: the order, init-first and declaration-count checks are off.
type DecorderSettings struct {
	DecOrder             string
	IgnoreUnderscoreVars bool
	CheckDecOrder        bool
	CheckInitFuncFirst   bool
	CheckDecNum          bool
	SkipTypeDecNum       bool
	SkipConstDecNum      bool
	SkipVarDecNum        bool
}

var decorderDefaultOrder = []string{"type", "const", "var", "func"}

// Order is the declaration order the analyzer enforces: the listed entries first, then the default order from the
// next position on.
func (s DecorderSettings) Order() string {
	if s.DecOrder == "" {
		return strings.Join(decorderDefaultOrder, ",")
	}
	return s.DecOrder
}

// UnmarshalJSON reads the settings as golangci-lint does: a string is a comma-separated list, a number or a ParseBool
// string is a bool, a null entry of dec-order keeps the default at its position.
func (s *DecorderSettings) UnmarshalJSON(raw []byte) error {
	l, err := readLenient("decorder", raw, "dec-order", "ignore-underscore-vars", "disable-dec-order-check",
		"disable-init-func-first-check", "disable-dec-num-check", "disable-type-dec-num-check",
		"disable-const-dec-num-check", "disable-var-dec-num-check")
	if err != nil {
		return err
	}
	*s = DecorderSettings{}
	items, err := l.items("dec-order")
	if err != nil {
		return err
	}
	order := make([]string, 0, len(decorderDefaultOrder))
	for i, it := range items {
		switch {
		case it != nil:
			order = append(order, *it)
		case i < len(decorderDefaultOrder):
			order = append(order, decorderDefaultOrder[i])
		default:
			order = append(order, "")
		}
	}
	if len(order) < len(decorderDefaultOrder) {
		order = append(order, decorderDefaultOrder[len(order):]...)
	}
	s.DecOrder = strings.Join(order, ",")
	err = l.flags(false, map[string]*bool{
		"ignore-underscore-vars":      &s.IgnoreUnderscoreVars,
		"disable-type-dec-num-check":  &s.SkipTypeDecNum,
		"disable-const-dec-num-check": &s.SkipConstDecNum,
		"disable-var-dec-num-check":   &s.SkipVarDecNum,
	})
	if err != nil {
		return err
	}
	var off struct{ order, init, num bool }
	err = l.flags(true, map[string]*bool{
		"disable-dec-order-check":       &off.order,
		"disable-init-func-first-check": &off.init,
		"disable-dec-num-check":         &off.num,
	})
	s.CheckDecOrder, s.CheckInitFuncFirst, s.CheckDecNum = !off.order, !off.init, !off.num
	return err
}
