package exit

import (
	"fmt"
	"os"
)

func Die(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format, args...)
	os.Exit(1)
}

func Fail(err error) {
	panic(err)
}

type Logger struct{ prefix string }

func (l *Logger) Fatal(msg string) {
	Die("%s%s\n", l.prefix, msg)
}
