package shapes

const t = true

const f = false

const typed bool = true

type B bool

const named B = true

type A = bool

const aliased A = true

func loops(x int) {
	for true {
	}
	for t {
	}
	for f {
	}
	for typed {
	}
	for named {
	}
	for aliased {
	}
	for !false {
	}
	for true && true {
	}
	for i := 0; true; {
		_ = i
	}
	for ; true; x++ {
	}
	for {
	}
	for x > 0 {
	}
L:
	for true {
		break L
	}
	{
		const true = false
		for true {
		}
	}
	{
		true := false
		for true {
		}
	}
	{
		const true = 1 == 1
		for true {
		}
	}
	for true {
		for true {
		}
	}
}
