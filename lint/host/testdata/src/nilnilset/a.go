package nilnilset

import "errors"

func Ptr() (*int, error) {
	return nil, nil
}

func Map() (map[string]int, error) {
	return nil, nil // want "return both a `nil` error and an invalid value: use a sentinel error instead"
}

func Three() (map[string]int, int, error) {
	return nil, 0, nil // want "return both a `nil` error and an invalid value: use a sentinel error instead"
}

func Opposite() (map[string]int, error) {
	m := map[string]int{}
	return m, errors.New("x") // want "return both a non-nil error and a valid value: use separate returns instead"
}
