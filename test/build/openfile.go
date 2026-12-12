package build

import (
	"os"
	"path/filepath"
)

func openFile(path string, flag int) (*os.File, error) {
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return root.OpenFile(filepath.Base(path), flag, 0o600)
}

func readFile(path string) ([]byte, error) {
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return root.ReadFile(filepath.Base(path))
}

func writeFile(path string, data []byte) error {
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer root.Close()
	return root.WriteFile(filepath.Base(path), data, 0o600)
}

func exists(path string) bool {
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return false
	}
	defer root.Close()
	_, err = root.Stat(filepath.Base(path))
	return err == nil
}

func (in Instrument) objectsUsable(dir string) bool {
	switch {
	case in.Cover != nil || in.Fuzz:
		return false
	case in.PGO == "off":
		return true
	case in.PGO == "":
		return !exists(filepath.Join(dir, "default.pgo"))
	}
	return false
}
