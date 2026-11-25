package shapes

//line gen.go:40
func moved(ch chan int) {
	select {
	case <-ch:
	}
}
