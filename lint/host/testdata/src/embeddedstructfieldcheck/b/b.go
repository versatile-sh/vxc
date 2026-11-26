package b

type Base struct{}

type Nested struct {
	Base // want `there must be an empty line separating embedded fields from regular fields`
	Name string
}
