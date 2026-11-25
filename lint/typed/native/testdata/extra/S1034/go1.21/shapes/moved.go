package shapes

//line gen.go:40
func moved(x interface{}) {
	switch x.(type) {
	case int:
		use(x.(int))
	}
}
