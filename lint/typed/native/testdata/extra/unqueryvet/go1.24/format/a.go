package format

import "fmt"

func F(t string) string {
	return fmt.Sprintf("SELECT * FROM %s", t) // want `avoid SELECT \* in format string - explicitly specify needed columns`
}
