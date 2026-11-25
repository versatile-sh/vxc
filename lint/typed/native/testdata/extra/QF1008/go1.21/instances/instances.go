package instances

type Inner struct{ F int }

type Gen[A, B any] struct{ Inner }

type One[A any] struct{ Inner }

func use() {
	_ = Gen[int, string]{}.Inner.F
	_ = One[int]{}.Inner.F
	_ = (&Gen[int, string]{}).Inner.F
}
