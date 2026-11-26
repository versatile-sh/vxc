package a

import (
	"fmt"
	"time"
)

func A() int { return 42 } // want `Magic number: 42, in <return> detected`

func B(x int) bool { return x > 100 } // want `Magic number: 100, in <return> detected`

func C(x int) int { return x * 7 } // want `Magic number: 7, in <return> detected`

func D() { time.Sleep(10) } // want `Magic number: 10, in <argument> detected`

func E(x int) {
	switch x {
	case 15: // want `Magic number: 15, in <case> detected`
	}
}

func F() {
	var y int
	y = 99
	_ = y
}

func G() { fmt.Println(77) } // want `Magic number: 77, in <argument> detected`

func H() float64 { return 0.5 } // want `Magic number: 0\.5, in <return> detected`
