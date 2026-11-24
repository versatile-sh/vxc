package hot

import "fmt"

func Key(a, b string) string {
	return fmt.Sprintf("%s/%s", a, b) // want `fmt.Sprintf in the hot function Key`
}

func Err(a string) error {
	return fmt.Errorf("bad %s", a)
}
