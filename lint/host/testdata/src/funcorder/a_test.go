package a

type W struct{}

func (w W) hidden() {} // want `unexported method "hidden" for struct "W" should be placed after the exported method "Shown"`

func (w W) Shown() {}
