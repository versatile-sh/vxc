package a

type T struct{ n int }

func (t T) Public() int { return t.n }

func (t T) private() int { return t.n } // want `unexported method "private" for struct "T" should be placed after the exported method "AnotherPublic"`

func (t T) AnotherPublic() int { return t.n }

func NewT() T { return T{} } // want `constructor "NewT" for struct "T" should be placed before struct method "Public"`

type U struct{}

func NewU() U { return U{} }

func (u U) B() {}

func (u U) A() {}

func helper() {}

func Exported() {}

type V struct{}

func (v V) z() {} // want `unexported method "z" for struct "V" should be placed after the exported method "Y"`

func (v V) Y() {}

func NewV() V { return V{} } // want `constructor "NewV" for struct "V" should be placed before struct method "z"`

func MustV() V { return V{} } // want `constructor "MustV" for struct "V" should be placed before struct method "z"`

func NewAlpha() V { return V{} } // want `constructor "NewAlpha" for struct "V" should be placed before struct method "z"`
