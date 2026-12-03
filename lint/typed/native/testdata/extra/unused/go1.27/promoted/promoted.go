package promoted

type leaf struct {
	value int
	spare int
}

type middle struct {
	leaf
	count int
}

type outer struct {
	middle
	name string
}

func Build() outer {
	return outer{value: 1, name: "x"}
}

type unusedOuter struct {
	middle
}

func Partial() any {
	return middle{count: 2}
}
