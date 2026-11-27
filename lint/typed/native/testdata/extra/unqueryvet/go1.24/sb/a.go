package sb

import "strings"

func F() string {
	var b strings.Builder
	b.WriteString("SELECT * ") // want `avoid SELECT \* - explicitly specify needed columns for better performance, maintainability and stability`
	b.WriteString("FROM users")
	return b.String()
}
