package any

func _(x interface{}) {}  //@ diag(re"any: interface{} can be replaced by any")

func _() {
	var x interface{}  //@ diag(re"any: interface{} can be replaced by any")
	const any = 1
	var y interface{} // nope: any is shadowed here
	_, _ = x, y
}
