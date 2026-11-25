package shapes

type T struct{ x int }

var _Cvar_x = &T{}

func _Cfunc_f() *T { return nil }

func copies(p *T, x T, pp **T) {
	_ = &*p
	_ = &(*p)
	_ = &*(p)
	_ = &(*(p))
	_ = *&x
	_ = *(&x)
	_ = (*(&x)).x
	_ = &**pp
	_ = &*_Cvar_x
	_ = &*(_Cvar_x)
	_ = &*_Cfunc_f()
	_ = *&_Cvar_x
	_ = &*new(T)
	_ = func() *T { return &*p }
}

var global = &*_Cvar_x
