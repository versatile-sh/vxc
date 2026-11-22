package p

import (
	"os"
	osx "os"
)

// Read reads the environment.
func Read() string {
	return os.Getenv("A")
}

// Look reads it through an alias.
func Look() {
	_, _ = osx.LookupEnv("B")
	_ = osx.Environ()
}

// Quiet touches os without reading the environment.
func Quiet() {
	_ = os.Args
}
