package dirs

import (
	"os"
	"path/filepath"
)

func closure() {
	func() {
		os.RemoveAll(os.TempDir())
	}()
	defer os.RemoveAll(os.TempDir())
	go os.RemoveAll(os.TempDir())
}

func viaVariable() error {
	d := os.TempDir()
	if len(d) > 1 {
		d = os.TempDir()
	}
	return os.RemoveAll(d)
}

func joined() error {
	dir, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	return os.RemoveAll(filepath.Join(dir, "app"))
}

func ignored() error {
	home, _ := os.UserHomeDir()
	_, err := os.UserConfigDir()
	_ = err
	return os.RemoveAll(home)
}

func errorOnly() error {
	_, err := os.UserHomeDir()
	if err != nil {
		return os.RemoveAll(err.Error())
	}
	return nil
}

func generic[T ~string](p T) error {
	if p == "" {
		return os.RemoveAll(os.TempDir())
	}
	return os.RemoveAll(string(p))
}

func use() { _ = generic("x") }

var remove = os.RemoveAll

func indirect() { _ = remove(os.TempDir()) }
