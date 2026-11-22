package p

func F[T interface{ ~int }](x T) interface{ M() } {
	return nil
}
