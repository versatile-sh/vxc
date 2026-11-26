package a

type T struct{ n int } // want `the methods of "T" use pointer receiver and non-pointer receiver\.`

func (t T) Value() int                    { return t.n }
func (t *T) Set(n int)                    { t.n = n }
func (t *T) UnmarshalJSON(b []byte) error { return nil }
func (t T) Skip() int                     { return 0 }
func (t *T) SkipToo()                     {}

type U struct{}

func (u U) A() {}
func (u U) B() {}

type V struct{} // want `the methods of "V" use pointer receiver and non-pointer receiver\.`

func (v V) Marshal()                      {}
func (v *V) Unmarshal()                   {}
func (v *V) UnmarshalText(b []byte) error { return nil }
func (v V) GobDecode(b []byte) error      { return nil }

type Y struct{}

func (y Y) Foo()                          {}
func (y *Y) UnmarshalJSON(b []byte) error { return nil }

type Z struct{} // want `the methods of "Z" use pointer receiver and non-pointer receiver\.`

func (z Z) Foo()  {}
func (z *Z) Bar() {}
