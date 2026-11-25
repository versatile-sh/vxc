package shapes

import (
	"fmt"
	f "fmt"

	fake "example.com/fmt"
)

const c = "c"

var sprint = fmt.Sprint

func sprints() {
	_ = fmt.Sprint("a")
	_ = fmt.Sprintf("a")
	_ = fmt.Sprintf("%d")
	_ = fmt.Sprintf("\x25d")
	_ = fmt.Sprintf("100%%")
	_ = fmt.Sprint(`raw`)
	_ = fmt.Sprintf(`raw %`)
	_ = fmt.Sprint(("a"))
	_ = (fmt.Sprint)("a")
	_ = f.Sprint("a")
	_ = fmt.Sprint("a", "b")
	_ = fmt.Sprint(1)
	_ = fmt.Sprint(c)
	_ = fmt.Sprint('a')
	_ = fmt.Sprintln("a")
	_ = sprint("a")
	_ = fake.Sprint("a")
	_ = fake.Sprintf("a")
	_ = fmt.Sprint(
		"a",
	)
}
