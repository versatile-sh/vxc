package sameline

import "fmt"

func Switch(x any) {
	switch v := x.(type) {
	case int:
		fmt.Println(v)
	case string:
	}
}

func Nested(a int) func(a int) int { return func(a int) int { return a } }
