package shapes

type F func()

type A = func()

type T struct{}

func (T) m() func()               { return nil }
func returnFunc() func()          { return nil }
func returnNamed() F              { return nil }
func returnAlias() A              { return nil }
func returnTwo() (func(), func()) { return nil, nil }
func returnInt() int              { return 0 }
func returnPtr() *func()          { return nil }
func returnAny() any              { return nil }

func generic[G ~func()](g G) G                  { return g }
func generic2[G any](g G) G                     { return g }
func generic3[G func() | func(int)](g G) G      { return g }
func generic4[G interface{ ~func() }](g G) G    { return g }
func identity[G ~func() func()](g G) func()     { return g() }
func makes[G ~func() func()](g G) func() func() { return g }

func calls(t T, f func() func(), m map[string]func() func(), ch chan func()) {
	defer returnFunc()
	defer returnNamed()
	defer returnAlias()
	defer returnTwo()
	defer returnInt()
	defer returnPtr()
	defer returnAny()
	defer (returnFunc)()
	defer (returnFunc())()
	defer t.m()
	defer T.m(t)
	defer f()
	defer f()()
	defer m["k"]()
	defer generic(F(nil))
	defer generic2(F(nil))
	defer generic3(func() {})
	defer generic4(func() {})
	defer identity(func() func() { return nil })
	defer makes(func() func() { return nil })()
	defer (<-ch)()
	defer func() func() { return nil }()
	defer close(ch)
	defer print()
	go returnFunc()
}
