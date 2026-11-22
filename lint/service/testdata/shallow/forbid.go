package p

import (
	"context"
	"fmt"
	. "fmt"
	f "fmt"
)

// Print writes to standard output.
func Print() {
	fmt.Println("a")
	f.Printf("b")
	Print("c")
}

// Root starts a context.
func Root() context.Context {
	return context.Background()
}

// Quiet formats without printing.
func Quiet() error {
	return fmt.Errorf("x")
}
