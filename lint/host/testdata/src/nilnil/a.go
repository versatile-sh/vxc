package nilnil

import "errors"

func Ptr() (*int, error) {
	return nil, nil // want "return both a `nil` error and an invalid value: use a sentinel error instead"
}

func Map() (map[string]int, error) {
	return nil, nil // want "return both a `nil` error and an invalid value: use a sentinel error instead"
}

func Three() (*int, int, error) {
	return nil, 0, nil
}

func Opposite() (*int, error) {
	v := 1
	return &v, errors.New("x")
}
