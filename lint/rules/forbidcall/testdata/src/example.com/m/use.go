package m

import (
	"context"
	. "context"
	"fmt"
	f "fmt"
	"os"
)

var ctx = context.Background() // want `use of .context.Background. forbidden because "inherit the caller context"`

const _ = len(fmt.Sprint(1))

func run(w *os.File) {
	fmt.Println("x") // want `use of .fmt.Println. forbidden because "write through an injected writer or logger"`
	f.Printf("x")    // want `use of .f.Printf. forbidden because "write through`
	fmt.Fprintln(w, "ok")
	fmt.Sprintf("ok")
	_ = context.TODO() // want `use of .context.TODO. forbidden because "inherit`
	_ = TODO()         // want `use of .TODO. forbidden because "inherit`
	_ = WithCancel
	go func() { fmt.Print() }() // want `use of .fmt.Print. forbidden`
	var fn = fmt.Println        // want `use of .fmt.Println. forbidden`
	_ = fn
	fmt.Println(fmt.Println) // want `use of .fmt.Println. forbidden` `use of .fmt.Println. forbidden`
}

type S struct {
	Println int
	Fmt     fmt.Stringer
}

func (S) Print() {}

func use(s S) {
	_ = s.Println
	s.Print()
	_ = S{Println: 1}
}
