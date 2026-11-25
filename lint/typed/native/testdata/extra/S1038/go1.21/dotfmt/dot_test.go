package dotfmt

import (
	"fmt"
	"testing"
)

func TestDot(t *testing.T) {
	t.Error(fmt.Sprintf("%d", 1))
	t.Fatal(fmt.Sprint(fmt.Sprintf("%d", 1)))
	fmt.Print(fmt.Sprintf("%d", 1))
}
