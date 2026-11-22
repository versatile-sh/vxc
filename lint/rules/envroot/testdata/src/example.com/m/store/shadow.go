package store

import "os"

type reader struct{}

func (reader) Getenv(string) string { return "" }

func Param(os reader) string { return os.Getenv("A") }

func Local() string {
	os := reader{}
	return os.Getenv("A")
}

func Reads() string { return os.Getenv("A") } // want `os.Getenv: read configuration once in the composition root`
