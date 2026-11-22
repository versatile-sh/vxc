package store

import . "os"

type env struct{}

func (env) Getenv(string) string { return "" }

func DotReads() string {
	return Getenv("A") // want `os.Getenv: read configuration once in the composition root`
}

func DotLookup() bool {
	_, ok := LookupEnv("A") // want `os.LookupEnv: read configuration once in the composition root`
	return ok
}

func DotDeclares() {
	Getenv := 1
	_ = Getenv
}
