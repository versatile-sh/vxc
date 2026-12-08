package gosec

import (
	"os"
	"os/exec"
)

func Run(name string) error {
	return exec.Command(
		name,
		"-v",
	).Run()
}

func Read(p string) ([]byte, error) {
	return os.ReadFile(
		p,
	)
}

func One(p string) ([]byte, error) {
	return os.ReadFile(p)
}
