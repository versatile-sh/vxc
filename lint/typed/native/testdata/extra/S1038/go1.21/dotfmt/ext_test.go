package dotfmt_test

import (
	"fmt"
	"log"
	"testing"
)

func TestExt(t *testing.T) {
	t.Log(fmt.Sprintf("%d", 1))
	log.Print(fmt.Sprintf("%d", 1))
	fmt.Println(fmt.Sprintf("%d", 1))
}
