package p

type T struct{ a int }

func (t *T) M(x struct{ b int }) (r struct{}) {
	return
}
