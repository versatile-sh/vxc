package unusedfields

// T has a field that is only written.
type T struct{ a int } // want "field a is unused"

// Set writes a.
func Set(t *T) { t.a = 1 }
