package store

import (
	"os"
	sys "os"
)

func Both() (string, string) {
	return os.Getenv("A"), sys.Getenv("B") // want `os.Getenv: read configuration once in the composition root` `os.Getenv: read configuration once in the composition root`
}
