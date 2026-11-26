package a

type T struct{}

func (t T) Method() (n int, err error) {
	x := 1 // want `variable name 'x' is too short for the scope of its usage`
	y := 2
	z := 3 // want `variable name 'z' is too short for the scope of its usage`
	_ = y
	_ = z
	_ = z
	_ = z
	_ = z
	_ = z
	return x, nil
}

func G[K any](v any, m map[string]int, ch chan int) {
	var k K          // want `variable name 'k' is too short for the scope of its usage`
	a, ok := v.(int) // want `variable name 'a' is too short for the scope of its usage` `variable name 'ok' is too short for the scope of its usage`
	b, ok2 := m["k"] // want `variable name 'b' is too short for the scope of its usage`
	c, ok3 := <-ch   // want `variable name 'c' is too short for the scope of its usage`
	i := 0           // want `variable name 'i' is too short for the scope of its usage`
	_ = 0
	_ = 0
	_ = 0
	_ = 0
	_ = 0
	_ = 0
	_ = k
	_, _, _ = a, b, c
	_, _, _ = ok, ok2, ok3
	_ = i
}

func H(db int, id int, ctx int) { // want `parameter name 'id' is too short for the scope of its usage` `parameter name 'db' is too short for the scope of its usage`
	_ = 0
	_ = 0
	_ = 0
	_ = 0
	_ = 0
	_ = 0
	_ = db
	_ = id
	_ = ctx
}
