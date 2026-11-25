package shapes

type S struct{ f interface{} }

func use(...interface{}) {}

func switches(x, y interface{}, s S) {
	switch x.(type) {
	case int:
		use(x.(int))
	}
	switch (x).(type) {
	case int:
		use(x.(int))
	}
	switch v := x.(type) {
	case int:
		use(v, x.(int))
	}
	switch z := 1; x.(type) {
	case int:
		use(z, x.(int))
	}
	switch x.(type) {
	case int, string:
		use(x.(int))
	}
	switch x.(type) {
	case int:
		use(x.(int), x.(int))
	case string:
		use(x.(string))
	case nil:
		use(x.(int))
	}
	switch x.(type) {
	case int:
		use(x.(int))
	case string:
		use(y.(string))
	}
	switch x.(type) {
	case int:
		use(x.(int))
	case string:
		use(x.(int))
	}
	switch x.(type) {
	case int:
		use((x).(int))
	}
	switch x.(type) {
	case int:
		use(x.((int)))
	}
	switch x.(type) {
	case int:
		f := func() { use(x.(int)) }
		f()
	}
	switch x.(type) {
	case int:
		use(s.f.(int))
	}
	switch s.f.(type) {
	case int:
		use(s.f.(int))
	}
	switch x.(type) {
	case error:
		use(x.(error).Error())
	}
	switch x.(type) {
	case int:
		x := y
		use(x.(int))
	}
	switch x.(type) {
	case int:
	}
	switch x.(type) {
	default:
		use(x.(int))
	}
}
