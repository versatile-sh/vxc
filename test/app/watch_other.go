//go:build !linux

package app

func watchDir(string, func(string)) func() {
	return func() {}
}
