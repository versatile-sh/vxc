package unconvertline

//line other.go:20
func _() {
	var x int
	_ = int(x) // want `unnecessary conversion`
}
