//go:build other

package twice

type T struct{}

func dup(a int) int { return a }

func (T) m(a int) int { return a }
