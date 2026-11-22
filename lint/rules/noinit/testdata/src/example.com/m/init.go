package m

func init() {} // want `don't use .init. function`

func init() { // want `don't use .init. function`
	func() { init := 1; _ = init }()
}

type T struct{}

func (T) init() {}

func (*T) init(x int) {}

func Init() {}

func initialize() {}

func f() {
	init := func() {}
	init()
}

func init[P any]() {} // want `don't use .init. function`
