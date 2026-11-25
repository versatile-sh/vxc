package m

import (
	"fmt"
	"os"
)

const (
	limit = 3
	name  = "m"
)

type (
	Row   struct{ N int }
	Table []Row
)

var (
	count = 1
	total = 2
)

func Show() { fmt.Println(os.Args, limit, name, count, total, Table{}) }
